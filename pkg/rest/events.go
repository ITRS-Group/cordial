package rest

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// MaxEventSize is the longest single "data:" line accepted by
// [ReadEvents]
const MaxEventSize = 16 << 20

// ReadEvents reads a server-sent events stream, as returned by
// [Client.Open], and calls fn with the data of each "data:" line, until
// fn returns false or the stream ends. Anything else, such as blank
// separator lines, comments (including a leading "#" line as sent by
// some servers), and other fields, is ignored. The data passed to fn is
// only valid until it returns. A nil error is returned if the stream
// ends cleanly or fn returns false, and a line longer than
// [MaxEventSize] is an error.
//
// Note that a server may keep a connection open after the last event,
// so r should not be read to the end unless the stream is known to
// finish. Stop in fn when the final event has been seen.
func ReadEvents(r io.Reader, fn func(data []byte) bool) error {
	br := bufio.NewReader(r)
	for {
		line, err := readLine(br)
		if data, ok := strings.CutPrefix(line, "data:"); ok {
			if !fn([]byte(strings.TrimPrefix(data, " "))) {
				return nil
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

// readLine reads a line, without the line ending, of at most
// MaxEventSize bytes
func readLine(br *bufio.Reader) (string, error) {
	var line []byte
	for {
		part, isPrefix, err := br.ReadLine()
		line = append(line, part...)
		if len(line) > MaxEventSize {
			return "", fmt.Errorf("rest: event exceeds %d bytes", MaxEventSize)
		}
		if err != nil || !isPrefix {
			return string(line), err
		}
	}
}
