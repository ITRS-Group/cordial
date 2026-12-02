package geneos

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/afero"
	"golang.org/x/net/html/charset"

	"github.com/itrs-group/cordial/pkg/host"
)

// maxGatewayXMLSize is the most that is read for a gateway setup file,
// which is held in memory to decode it
const maxGatewayXMLSize = 512 << 20

type gatewayReadOptions struct {
	host               host.Host
	insecureSkipVerify bool
	timeout            time.Duration
}

// GatewayReadOption configures ReadGateway.
type GatewayReadOption func(*gatewayReadOptions)

// WithGatewayReadHost selects the host used to open filesystem sources.
func WithGatewayReadHost(h host.Host) GatewayReadOption {
	return func(options *gatewayReadOptions) { options.host = h }
}

// WithGatewayInsecureSkipVerify disables TLS certificate verification for an
// HTTPS source. Use it only when the server certificate cannot be validated
// through the normal trust store.
func WithGatewayInsecureSkipVerify() GatewayReadOption {
	return func(options *gatewayReadOptions) {
		options.insecureSkipVerify = true
	}
}

// defaultGatewayTimeout is the total time allowed to fetch a gateway
// setup file from a URL unless changed with [WithGatewayTimeout]
var defaultGatewayTimeout = 60 * time.Second

// WithGatewayTimeout sets the total HTTP request timeout, which
// defaults to 60 seconds. Zero leaves the request without a timeout;
// negative values are rejected.
func WithGatewayTimeout(timeout time.Duration) GatewayReadOption {
	return func(options *gatewayReadOptions) {
		options.timeout = timeout
	}
}

// parseGatewaySource returns source as a URL if it is an HTTP(S) or file
// URL, or has any other scheme followed by "//", and otherwise as a path
// in the Path field of a URL without a scheme. This means that paths
// such as `C:\gateway\setup.xml` or `gw:1.xml`, which url.Parse would
// treat as having a scheme, can be used.
func parseGatewaySource(source string) (*url.URL, error) {
	lower := strings.ToLower(source)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "file:") {
		return url.Parse(source)
	}
	if scheme, _, found := strings.Cut(source, "://"); found && isURLScheme(scheme) {
		return url.Parse(source)
	}
	return &url.URL{Path: source}, nil
}

// isURLScheme returns true if s is a valid URL scheme of more than a
// single letter, which is a Windows drive
func isURLScheme(s string) bool {
	if len(s) < 2 || !('a' <= s[0]|0x20 && s[0]|0x20 <= 'z') {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

// ReadGateway reads Gateway XML from a local path, a file URL, or an HTTP(S) URL.
//
// The order of the child elements of every element in the document is
// remembered, not the document itself, so that when the Gateway is
// written with WriteGateway or Gateway.MarshalOrdered the differently
// named sibling elements, including those that are only kept in the
// Other fields, are in the same order as they were read. See
// Gateway.MarshalOrdered and the package README for what is and is not
// preserved.
func ReadGateway(source string, options ...GatewayReadOption) (*Gateway, error) {
	return ReadGatewayContext(context.Background(), source, options...)
}

// ReadGatewayContext reads Gateway XML from a local path, a file URL, or an
// HTTP(S) URL. The context cancels HTTP requests and is checked before local
// file operations and XML decoding.
func ReadGatewayContext(ctx context.Context, source string, options ...GatewayReadOption) (*Gateway, error) {
	if ctx == nil {
		return nil, errors.New("gateway context is nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if source == "" {
		return nil, errors.New("gateway source is empty")
	}
	readOptions := &gatewayReadOptions{host: host.Localhost, timeout: defaultGatewayTimeout}
	for _, option := range options {
		if option != nil {
			option(readOptions)
		}
	}
	if readOptions.host == nil {
		return nil, errors.New("gateway read host is nil")
	}

	parsed, err := parseGatewaySource(source)
	if err != nil {
		return nil, fmt.Errorf("parse gateway source %q: %w", source, err)
	}
	if readOptions.timeout < 0 {
		return nil, errors.New("gateway HTTP timeout cannot be negative")
	}
	if readOptions.insecureSkipVerify && parsed.Scheme != "https" {
		return nil, errors.New("insecure TLS option requires an HTTPS gateway source")
	}

	var input io.ReadCloser
	switch parsed.Scheme {
	case "http", "https":
		client := &http.Client{Transport: http.DefaultTransport, Timeout: readOptions.timeout}
		if readOptions.insecureSkipVerify {
			transport, ok := http.DefaultTransport.(*http.Transport)
			if !ok {
				return nil, errors.New("cannot configure insecure TLS with a custom default transport")
			}
			transport = transport.Clone()
			tlsConfig := transport.TLSClientConfig
			if tlsConfig == nil {
				tlsConfig = &tls.Config{}
			} else {
				tlsConfig = tlsConfig.Clone()
			}
			tlsConfig.InsecureSkipVerify = true // Explicitly requested by the caller.
			transport.TLSClientConfig = tlsConfig
			client.Transport = transport
			defer transport.CloseIdleConnections()
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
		if err != nil {
			return nil, fmt.Errorf("create request for gateway XML %q: %w", source, err)
		}
		response, err := client.Do(request)
		if err != nil {
			return nil, fmt.Errorf("get gateway XML from %q: %w", source, err)
		}
		if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
			response.Body.Close()
			return nil, fmt.Errorf("get gateway XML from %q: HTTP %s", source, response.Status)
		}
		input = response.Body
	case "file":
		if parsed.Host != "" && !strings.EqualFold(parsed.Host, "localhost") {
			return nil, fmt.Errorf("file URL host %q is not local", parsed.Host)
		}
		if parsed.Path == "" {
			return nil, errors.New("file URL has an empty path")
		}
		input, err = readOptions.host.Open(filepath.FromSlash(parsed.Path))
		if err != nil {
			return nil, fmt.Errorf("open gateway XML %q: %w", source, err)
		}
	case "":
		input, err = readOptions.host.Open(source)
		if err != nil {
			return nil, fmt.Errorf("open gateway XML %q: %w", source, err)
		}
	default:
		return nil, fmt.Errorf("unsupported gateway source scheme %q", parsed.Scheme)
	}
	defer input.Close()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	data, err := io.ReadAll(io.LimitReader(input, maxGatewayXMLSize+1))
	if err != nil {
		return nil, fmt.Errorf("read gateway XML from %q: %w", source, err)
	}
	if len(data) > maxGatewayXMLSize {
		return nil, fmt.Errorf("gateway XML from %q is larger than %d bytes", source, maxGatewayXMLSize)
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel
	var gateway Gateway
	if err := decoder.Decode(&gateway); err != nil {
		line, column := decoder.InputPos()
		return nil, fmt.Errorf("decode gateway XML from %q at line %d, column %d: %w", source, line, column, err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// the original bytes are not kept, only the order of the elements and the
	// elements that the model does not write as they were, and if that cannot
	// be built the Gateway is written as the model does
	if utf8Data, err := utf8Document(data); err == nil {
		if model, err := xml.MarshalIndent(&gateway, "", "  "); err == nil {
			if order, err := buildXMLOrder(utf8Data, model); err == nil {
				gateway.source = order
			}
		}
	}
	return &gateway, nil
}

// DefaultGatewayHistoryLimit is the number of numbered Gateway history files
// retained by WriteGateway when Backup is requested and
// WithGatewayHistoryLimit is omitted or called with zero.
// This matches the Gateway binary's default history retention.
const DefaultGatewayHistoryLimit = 10

type gatewayWriteOptions struct {
	host         host.Host
	backup       bool
	overwrite    bool
	historyLimit int
	orderFrom    *Gateway
	orderWarning func(error)
}

// GatewayWriteOption configures WriteGateway.
type GatewayWriteOption func(*gatewayWriteOptions)

// WithGatewayWriteHost selects the host used for writes and history backups.
func WithGatewayWriteHost(h host.Host) GatewayWriteOption {
	return func(options *gatewayWriteOptions) { options.host = h }
}

// WithGatewayBackup enables numbered history backups when replacing a file.
func WithGatewayBackup() GatewayWriteOption {
	return func(options *gatewayWriteOptions) {
		options.backup = true
	}
}

// WithGatewayOverwrite permits replacing an existing file without a backup.
func WithGatewayOverwrite() GatewayWriteOption {
	return func(options *gatewayWriteOptions) {
		options.overwrite = true
	}
}

// WithGatewayHistoryLimit sets how many numbered backups are retained.
// A zero limit uses DefaultGatewayHistoryLimit.
func WithGatewayHistoryLimit(limit int) GatewayWriteOption {
	return func(options *gatewayWriteOptions) {
		options.historyLimit = limit
	}
}

// WithGatewayOrderFrom writes the sibling elements in the order of the
// document that src was read from, instead of that of the Gateway that
// is written. See Gateway.PreserveOrderOf.
func WithGatewayOrderFrom(src *Gateway) GatewayWriteOption {
	return func(options *gatewayWriteOptions) { options.orderFrom = src }
}

// WithGatewayOrderWarning sets a function that is called with a
// *GatewayOrderError if the order of the elements could not be restored
// and the Gateway was written in the order encoding/xml uses instead.
// Without it this is not reported.
func WithGatewayOrderWarning(warn func(error)) GatewayWriteOption {
	return func(options *gatewayWriteOptions) { options.orderWarning = warn }
}

func evalGatewayWriteOptions(options ...GatewayWriteOption) (*gatewayWriteOptions, error) {
	result := &gatewayWriteOptions{host: host.Localhost}
	for _, option := range options {
		if option != nil {
			option(result)
		}
	}
	if result.host == nil {
		return nil, errors.New("gateway write host is nil")
	}
	if result.backup && result.overwrite {
		return nil, errors.New("gateway write cannot request both backup and overwrite")
	}
	if result.historyLimit < 0 {
		return nil, errors.New("gateway history limit cannot be negative")
	}
	return result, nil
}

// WriteGateway serializes gateway to destination. Backup rotation mirrors the
// Gateway binary: older numbered history files shift upward and the current
// file becomes destination_0001.history, with the oldest copy pruned at the
// configured limit. WithGatewayOverwrite replaces an existing file without a
// backup. It returns the new backup path, if created.
//
// Sibling elements are written in the order of the document that the
// Gateway was read from, see Gateway.MarshalOrdered.
func WriteGateway(destination string, gateway *Gateway, options ...GatewayWriteOption) (backupPath string, err error) {
	if destination == "" {
		return "", errors.New("gateway destination is empty")
	}
	if gateway == nil {
		return "", errors.New("gateway is nil")
	}

	writeOptions, err := evalGatewayWriteOptions(options...)
	if err != nil {
		return "", err
	}

	order := gateway.source
	if writeOptions.orderFrom != nil {
		order = writeOptions.orderFrom.source
	}
	data, err := marshalGatewayOrdered(gateway, order)
	if err != nil {
		var orderErr *GatewayOrderError
		if !errors.As(err, &orderErr) {
			return "", err
		}
		if writeOptions.orderWarning != nil {
			writeOptions.orderWarning(orderErr)
		}
	}

	return WriteGatewayData(destination, data, options...)
}

// WriteGatewayData writes the XML data, as it is, to destination in
// the same way as WriteGateway, with the same locking, history backup,
// host and file mode handling. It is for callers that have edited
// a setup file as text and must not have it serialized again.
func WriteGatewayData(destination string, data []byte, options ...GatewayWriteOption) (backupPath string, err error) {
	if destination == "" {
		return "", errors.New("gateway destination is empty")
	}
	writeOptions, err := evalGatewayWriteOptions(options...)
	if err != nil {
		return "", err
	}
	h := writeOptions.host

	lockPath := destination + ".lck"
	if err := h.Mkdir(lockPath, 0o700); err != nil {
		return "", fmt.Errorf("lock gateway destination %q: %w", destination, err)
	}
	defer h.Remove(lockPath)

	info, err := h.Lstat(destination)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("stat gateway destination %q: %w", destination, err)
	}
	if err == nil {
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("gateway destination %q is not a regular file", destination)
		}
		if !writeOptions.backup && !writeOptions.overwrite {
			return "", fmt.Errorf("gateway destination %q exists; choose backup or overwrite: %w", destination, fs.ErrExist)
		}
	}

	directory := h.Dir(destination)
	temporary, err := afero.TempFile(h.GetFs(), directory, "."+h.Base(destination)+".tmp-")
	if err != nil {
		return "", fmt.Errorf("create temporary gateway file in %q: %w", directory, err)
	}
	temporaryPath := temporary.Name()
	defer h.Remove(temporaryPath)

	mode := fs.FileMode(0o600)
	if info != nil {
		mode = info.Mode().Perm()
	}
	writeErr := func() (err error) {
		defer func() { err = errors.Join(err, temporary.Close()) }()
		if err := h.GetFs().Chmod(temporaryPath, mode); err != nil {
			return err
		}
		if _, err := temporary.Write(data); err != nil {
			return err
		}
		if h.IsLocalhost() {
			return temporary.Sync()
		}
		return nil
	}()
	if writeErr != nil {
		return "", fmt.Errorf("write temporary gateway file: %w", writeErr)
	}

	if info != nil && writeOptions.backup {
		historyLimit := writeOptions.historyLimit
		if historyLimit == 0 {
			historyLimit = DefaultGatewayHistoryLimit
		}
		if err := rotateGatewayHistory(h, destination, historyLimit); err != nil {
			return "", err
		}
		backupPath = gatewayHistoryPath(destination, 1)
		if err := h.Rename(destination, backupPath); err != nil {
			return "", fmt.Errorf("backup existing gateway file to %q: %w", backupPath, err)
		}
	}

	if err := h.Rename(temporaryPath, destination); err != nil {
		if backupPath != "" {
			if restoreErr := h.Rename(backupPath, destination); restoreErr != nil {
				return backupPath, errors.Join(fmt.Errorf("install gateway file: %w", err), fmt.Errorf("restore backup %q: %w", backupPath, restoreErr))
			}
		}
		return "", fmt.Errorf("install gateway file %q: %w", destination, err)
	}
	return backupPath, nil
}

func rotateGatewayHistory(h host.Host, destination string, limit int) error {
	oldest := gatewayHistoryPath(destination, limit)
	if err := h.Remove(oldest); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove oldest gateway history %q: %w", oldest, err)
	}
	for sequence := limit - 1; sequence >= 1; sequence-- {
		from := gatewayHistoryPath(destination, sequence)
		if _, err := h.Lstat(from); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return fmt.Errorf("stat gateway history %q: %w", from, err)
		}
		to := gatewayHistoryPath(destination, sequence+1)
		if err := h.Rename(from, to); err != nil {
			return fmt.Errorf("shift gateway history from %q to %q: %w", from, to, err)
		}
	}
	return nil
}

func gatewayHistoryPath(destination string, sequence int) string {
	return fmt.Sprintf("%s_%04d.history", destination, sequence)
}
