/*
Copyright © 2022 ITRS Group

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.

You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package commands

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"strings"

	"github.com/itrs-group/cordial/pkg/geneos/xpath"
)

// the longest single line, i.e. message, accepted from a stream
const maxStreamLine = 16 << 20

// Event is a piece of command output received from a Gateway while the
// command runs
type Event struct {
	// Stream is the output stream, one of "stdout", "stderr" or
	// "execLog"
	Stream string

	// Text is the output, exactly as sent by the Gateway. It may span
	// many lines and need not end with a newline.
	Text string

	// MimeType is the type of the output of this stream, as announced
	// by the Gateway at the start of the command, e.g. "text/plain".
	MimeType string
}

// Stream runs a command against a single target and returns the output
// as it is produced, rather than when the command finishes, using the
// Gateway's server-sent events response format. Use it for long running
// commands and for output that could be larger than the Gateway's
// maximum buffer size for normal responses.
//
// Each iteration yields either an Event or an error, after which the
// iteration ends. An error is yielded if the request fails, if the
// Gateway rejects the command, if the command reports an error status
// or if the stream is cut off before it finishes. Errors reported by
// the Gateway are an [*Error]. Stopping the iteration early, or
// cancelling ctx, closes the connection which cancels the command on
// the Gateway if it has not finished.
//
// The target must match exactly one data item, otherwise the Gateway
// rejects the command. Use ctx to limit the time taken. Any Timeout on
// an HTTP client supplied with [HTTPClient] does not apply to streams.
//
//	for ev, err := range c.Stream(ctx, "/PLUGIN:lastSampleInfo", target) {
//		if err != nil {
//			return err
//		}
//		fmt.Print(ev.Text)
//	}
func (c *Connection) Stream(ctx context.Context, command string, target *xpath.XPath, args ...ArgOption) iter.Seq2[Event, error] {
	return func(yield func(Event, error) bool) {
		ra, err := c.resolveArguments(ctx, command, target, args)
		if err != nil {
			yield(Event{}, err)
			return
		}
		defer ra.clear()
		u, err := c.endpointURL(endpoint)
		if err != nil {
			yield(Event{}, err)
			return
		}

		// a client timeout includes reading the body, so use a copy of
		// the client, sharing its transport, without one
		client := *c.httpClient()
		client.Timeout = 0

		var resp *http.Response
		for {
			req, err := c.newRequest(ctx, http.MethodPost, u, &Command{Name: command, Target: target, Args: ra.body()}, "text/event-stream")
			if err != nil {
				yield(Event{}, err)
				return
			}
			if resp, err = client.Do(req); err != nil {
				yield(Event{}, err)
				return
			}
			if resp.StatusCode <= 299 {
				break
			}
			err = c.streamError(resp)
			resp.Body.Close()
			if !ra.retry(err) {
				yield(Event{}, err)
				return
			}
		}
		defer resp.Body.Close()

		var mimetypes MimeTypes
		var out CommandResponse
		finished := false
		err = readMessages(resp.Body, func(m streamMessage) bool {
			if m.MimeType != nil {
				mimetypes = m.MimeType
			}
			for _, o := range m.output() {
				out.add(o)
				o.MimeType = mimetypes[o.Stream]
				if !yield(o, nil) {
					// stop reading, the deferred close ends the command
					finished = true
					return false
				}
			}
			switch m.Status {
			case "":
				return true
			case "error":
				yield(Event{}, &Error{StatusCode: resp.StatusCode, Status: "error", Message: out.errorText()})
			}
			finished = true
			return false
		})
		if finished {
			return
		}
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		yield(Event{}, fmt.Errorf("stream ended without a status: %w", err))
	}
}

// streamError returns the error for a stream request that was rejected
// with an HTTP error status. The Gateway sends command errors in the
// same stream format, and other errors as JSON. As with any stream, the
// Gateway does not close the connection after the final status message
// so the body must not be read to the end once there is a status.
func (c *Connection) streamError(resp *http.Response) error {
	var body bytes.Buffer
	var out CommandResponse
	var status string
	err := readMessages(io.TeeReader(io.LimitReader(resp.Body, maxResponseSize), &body), func(m streamMessage) bool {
		for _, o := range m.output() {
			out.add(o)
		}
		status = m.Status
		return status == ""
	})
	if status != "" {
		return &Error{StatusCode: resp.StatusCode, Status: resp.Status, Message: out.errorText()}
	}
	if err != nil && body.Len() == 0 {
		return err
	}

	_, err = c.errorResponse(resp, body.Bytes())
	return err
}

// add appends the output in the event to the response
func (cr *CommandResponse) add(ev Event) {
	switch ev.Stream {
	case "stdout":
		cr.Stdout += ev.Text
	case "stderr":
		cr.Stderr += ev.Text
	case "execLog":
		cr.ExecLog += ev.Text
	}
}

// streamMessage is the content of one "data:" line from a stream.
// There are three kinds: an initial one listing the mimetypes of the
// output streams, any number of output messages, and a final one with
// the command status.
type streamMessage struct {
	MimeType MimeTypes `json:"mimetype"`
	Stdout   *string   `json:"stdout"`
	Stderr   *string   `json:"stderr"`
	ExecLog  *string   `json:"execLog"`
	Status   string    `json:"status"`
}

// output returns the output in the message as events
func (m streamMessage) output() (events []Event) {
	if m.Stdout != nil {
		events = append(events, Event{Stream: "stdout", Text: *m.Stdout})
	}
	if m.Stderr != nil {
		events = append(events, Event{Stream: "stderr", Text: *m.Stderr})
	}
	if m.ExecLog != nil {
		events = append(events, Event{Stream: "execLog", Text: *m.ExecLog})
	}
	return
}

// readMessages reads messages from a server-sent events stream and
// calls fn for each, until fn returns false or the stream ends. Only
// "data:" lines are used; anything else, such as the Gateway's initial
// "#Geneos Command Stream" line, blank separator lines and SSE comments
// and fields, is ignored. A nil error is returned if the stream ends
// cleanly.
func readMessages(r io.Reader, fn func(streamMessage) bool) error {
	br := bufio.NewReader(r)
	for {
		line, err := readLine(br)
		if len(line) > 0 {
			if data, ok := strings.CutPrefix(line, "data:"); ok {
				var m streamMessage
				if jerr := json.Unmarshal([]byte(strings.TrimPrefix(data, " ")), &m); jerr != nil {
					return fmt.Errorf("invalid stream message: %w", jerr)
				}
				if !fn(m) {
					return nil
				}
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

// readLine reads a line, without the line ending, of at most
// maxStreamLine bytes
func readLine(br *bufio.Reader) (string, error) {
	var line []byte
	for {
		part, isPrefix, err := br.ReadLine()
		line = append(line, part...)
		if len(line) > maxStreamLine {
			return "", fmt.Errorf("stream message exceeds %d bytes", maxStreamLine)
		}
		if err != nil || !isPrefix {
			return string(line), err
		}
	}
}
