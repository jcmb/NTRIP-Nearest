package upstream

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http/httputil"
	"strings"
	"time"

	ntrip "github.com/peinser/go-ntrip"
)

// Credentials holds NTRIP basic-auth credentials.
type Credentials struct {
	Username string
	Password string
}

// ErrorResponse is an upstream HTTP error to forward to the client.
type ErrorResponse struct {
	StatusLine string
	Code       int
	Header     map[string][]string
	Body       []byte
	Raw        []byte
}

func (e *ErrorResponse) Error() string {
	if e.StatusLine != "" {
		return e.StatusLine
	}
	if e.Code > 0 {
		return fmt.Sprintf("upstream HTTP %d", e.Code)
	}
	return "upstream error"
}

func unauthorizedResponse(body string) *ErrorResponse {
	msg := body
	if msg == "" {
		msg = "Unauthorized"
	}
	return &ErrorResponse{
		StatusLine: "HTTP/1.1 401 Unauthorized",
		Code:       401,
		Body:       []byte(msg),
		Raw:        []byte("HTTP/1.1 401 Unauthorized\r\nContent-Type: text/plain\r\nConnection: close\r\nContent-Length: " + fmt.Sprint(len(msg)) + "\r\n\r\n" + msg),
	}
}

// Stream is an upstream correction stream with GGA upload.
type Stream struct {
	conn         net.Conn
	reader       io.Reader
	writeTimeout time.Duration
}

func (s *Stream) Read(p []byte) (int, error) {
	return s.reader.Read(p)
}

func (s *Stream) WriteGGA(sentence string) error {
	sentence = strings.TrimRight(strings.TrimSpace(sentence), "\r\n")
	if err := ntrip.ValidateGGA(sentence); err != nil {
		return err
	}
	data := []byte(sentence + "\r\n")
	if s.writeTimeout > 0 {
		_ = s.conn.SetWriteDeadline(time.Now().Add(s.writeTimeout))
		defer s.conn.SetWriteDeadline(time.Time{})
	}
	_, err := s.conn.Write(data)
	return err
}

func (s *Stream) Close() error {
	return s.conn.Close()
}

// Client connects to the upstream Trimble caster.
type Client struct {
	BaseURL     string
	UserAgent   string
	DialTimeout time.Duration
	Logger      *slog.Logger
	LogWire     bool
}

func (c *Client) debug(msg string, args ...any) {
	if c.Logger != nil {
		c.Logger.Debug(msg, args...)
	}
}

func (c *Client) info(msg string, args ...any) {
	if c.Logger != nil {
		c.Logger.Info(msg, args...)
	}
}

func (c *Client) logOutboundRequest(req string, ep endpoint) {
	if c.Logger == nil {
		return
	}
	c.Logger.Debug("upstream outbound HTTP exact",
		"dial_addr", ep.DialAddr,
		"full_url", ep.FullURL,
		"request_uri", ep.RequestURI,
		"host_header", ep.HostHeader,
		"bytes_on_wire", len(req),
		"request", formatHTTPRequestForLog(req),
	)
	if c.LogWire {
		c.Logger.Debug("upstream outbound HTTP wire",
			"dial_addr", ep.DialAddr,
			"request_uri", ep.RequestURI,
			"wire", wirePreview(req),
		)
	}
}

func (c *Client) dialTimeout() time.Duration {
	if c.DialTimeout > 0 {
		return c.DialTimeout
	}
	return 10 * time.Second
}

// FetchSourcetable retrieves the authenticated STR sourcetable.
func (c *Client) FetchSourcetable(ctx context.Context, cred Credentials, clientHeaders map[string][]string) (ntrip.Sourcetable, *ErrorResponse, error) {
	path := "/"
	body, resp, er, err := c.fetchGETBody(ctx, path, cred, clientHeaders, nil)
	if err != nil {
		return ntrip.Sourcetable{}, nil, err
	}
	if er != nil {
		return ntrip.Sourcetable{}, er, nil
	}
	if cred.Username != "" || cred.Password != "" {
		if resp.Code == 401 {
			return ntrip.Sourcetable{}, unauthorizedResponse(string(body)), nil
		}
		if len(body) == 0 || !strings.Contains(string(body), "STR;") {
			return ntrip.Sourcetable{}, unauthorizedResponse("no authorized streams for credentials"), nil
		}
	}
	st, err := ntrip.ParseSourcetable(string(body))
	if err != nil {
		return ntrip.Sourcetable{}, nil, err
	}
	if cred.Username != "" || cred.Password != "" {
		if len(st.Streams) == 0 {
			return ntrip.Sourcetable{}, unauthorizedResponse("no authorized streams for credentials"), nil
		}
	}
	return st, nil, nil
}

// FetchRaw performs an upstream GET and returns the response body (e.g. sourcetable text).
func (c *Client) FetchRaw(ctx context.Context, pathQuery string, cred Credentials, clientHeaders map[string][]string) ([]byte, *ErrorResponse, error) {
	body, _, er, err := c.fetchGETBody(ctx, pathQuery, cred, clientHeaders, nil)
	if err != nil {
		return nil, nil, err
	}
	if er != nil {
		return nil, er, nil
	}
	return body, nil, nil
}

func (c *Client) fetchGETBody(ctx context.Context, pathQuery string, cred Credentials, clientHeaders map[string][]string, overrides map[string]string) ([]byte, httpResponse, *ErrorResponse, error) {
	ep, err := c.resolveEndpoint(pathQuery)
	if err != nil {
		return nil, httpResponse{}, nil, err
	}

	c.info("upstream TCP dial starting",
		"op", "fetch_body",
		"dial_addr", ep.DialAddr,
		"host_header", ep.HostHeader,
		"request_uri", ep.RequestURI,
		"full_url", ep.FullURL,
		"user", cred.Username,
	)

	conn, err := (&net.Dialer{Timeout: c.dialTimeout()}).DialContext(ctx, "tcp", ep.DialAddr)
	if err != nil {
		c.info("upstream TCP dial failed", "dial_addr", ep.DialAddr, "error", err)
		return nil, httpResponse{}, nil, err
	}
	defer conn.Close()

	c.debug("upstream TCP connected", "dial_addr", ep.DialAddr, "local", conn.LocalAddr().String(), "remote", conn.RemoteAddr().String())

	headers := mergeUpstreamHeaders(clientHeaders, cred, c.UserAgent, overrides)
	req := buildGET(ep.RequestURI, ep.HostHeader, headers)
	c.logOutboundRequest(req, ep)

	if _, err := conn.Write([]byte(req)); err != nil {
		c.info("upstream write failed", "dial_addr", ep.DialAddr, "error", err)
		return nil, httpResponse{}, nil, err
	}

	reader := bufio.NewReaderSize(conn, 32*1024)
	resp, err := readHTTPResponse(reader)
	if err != nil {
		c.info("upstream read response failed", "dial_addr", ep.DialAddr, "error", err)
		return nil, httpResponse{}, nil, err
	}

	c.info("upstream HTTP response headers",
		"request_uri", ep.RequestURI,
		"status", resp.StatusLine,
		"http_code", resp.Code,
		"chunked", transferChunked(resp.Header),
	)

	bodyReader := io.Reader(&bufConn{Conn: conn, reader: reader})
	if transferChunked(resp.Header) {
		bodyReader = httputil.NewChunkedReader(bodyReader)
	}
	body, err := io.ReadAll(bodyReader)
	if err != nil {
		c.info("upstream read body failed", "request_uri", ep.RequestURI, "error", err)
		return nil, httpResponse{}, nil, err
	}

	c.debug("upstream HTTP response body",
		"request_uri", ep.RequestURI,
		"bytes", len(body),
		"preview", previewBody(body, 512),
	)

	if resp.Code < 200 || resp.Code > 299 {
		er := &ErrorResponse{
			StatusLine: resp.StatusLine,
			Code:       resp.Code,
			Header:     resp.Header,
			Body:       body,
			Raw:        append(resp.RawHeader, body...),
		}
		return nil, resp, er, nil
	}
	return body, resp, nil, nil
}

// Connect opens a rover stream at pathQuery (e.g. /MOUNT or /).
func (c *Client) Connect(ctx context.Context, pathQuery string, cred Credentials, clientHeaders map[string][]string, overrides map[string]string) (*Stream, *ErrorResponse, error) {
	ep, err := c.resolveEndpoint(pathQuery)
	if err != nil {
		return nil, nil, err
	}

	c.info("upstream TCP dial starting",
		"op", "stream",
		"dial_addr", ep.DialAddr,
		"host_header", ep.HostHeader,
		"request_uri", ep.RequestURI,
		"full_url", ep.FullURL,
		"user", cred.Username,
	)

	conn, err := (&net.Dialer{Timeout: c.dialTimeout()}).DialContext(ctx, "tcp", ep.DialAddr)
	if err != nil {
		c.info("upstream TCP dial failed", "dial_addr", ep.DialAddr, "error", err)
		return nil, nil, err
	}

	c.debug("upstream TCP connected", "dial_addr", ep.DialAddr, "local", conn.LocalAddr().String(), "remote", conn.RemoteAddr().String())

	headers := mergeUpstreamHeaders(clientHeaders, cred, c.UserAgent, overrides)
	req := buildGET(ep.RequestURI, ep.HostHeader, headers)
	c.logOutboundRequest(req, ep)

	if _, err := conn.Write([]byte(req)); err != nil {
		conn.Close()
		c.info("upstream write failed", "dial_addr", ep.DialAddr, "error", err)
		return nil, nil, err
	}
	reader := bufio.NewReaderSize(conn, 32*1024)
	resp, err := readHTTPResponse(reader)
	if err != nil {
		conn.Close()
		c.info("upstream read response failed", "dial_addr", ep.DialAddr, "error", err)
		return nil, nil, err
	}

	c.info("upstream HTTP response headers",
		"request_uri", ep.RequestURI,
		"status", resp.StatusLine,
		"http_code", resp.Code,
		"chunked", transferChunked(resp.Header),
	)

	if resp.Code < 200 || resp.Code > 299 {
		body, _ := io.ReadAll(reader)
		c.debug("upstream HTTP error body", "bytes", len(body), "preview", previewBody(body, 512))
		er := &ErrorResponse{
			StatusLine: resp.StatusLine,
			Code:       resp.Code,
			Header:     resp.Header,
			Body:       body,
			Raw:        append(resp.RawHeader, body...),
		}
		conn.Close()
		return nil, er, nil
	}
	body := &bufConn{Conn: conn, reader: reader}
	streamReader := io.Reader(body)
	if transferChunked(resp.Header) {
		streamReader = httputil.NewChunkedReader(body)
	}
	c.info("upstream stream established", "request_uri", ep.RequestURI, "dial_addr", ep.DialAddr)
	return &Stream{conn: conn, reader: streamReader, writeTimeout: c.dialTimeout()}, nil, nil
}

// ConnectMountpoint opens a stream for a mountpoint name.
func (c *Client) ConnectMountpoint(ctx context.Context, cred Credentials, mountpoint string, clientHeaders map[string][]string, overrides map[string]string) (*Stream, *ErrorResponse, error) {
	path := "/" + strings.TrimPrefix(mountpoint, "/")
	return c.Connect(ctx, path, cred, clientHeaders, overrides)
}

// ConnectPassthrough forwards the client path and all client headers upstream.
func (c *Client) ConnectPassthrough(ctx context.Context, cred Credentials, pathQuery string, clientHeaders map[string][]string) (*Stream, *ErrorResponse, error) {
	if !strings.HasPrefix(pathQuery, "/") {
		pathQuery = "/" + pathQuery
	}
	return c.Connect(ctx, pathQuery, cred, clientHeaders, nil)
}

type httpResponse struct {
	StatusLine string
	Code       int
	Header     map[string][]string
	RawHeader  []byte
}

func readHTTPResponse(r *bufio.Reader) (httpResponse, error) {
	var rawHeader strings.Builder
	statusLine, err := readLine(r)
	if err != nil {
		return httpResponse{}, err
	}
	rawHeader.WriteString(statusLine + "\r\n")
	code := parseStatusCode(statusLine)
	header := make(map[string][]string)
	for {
		line, err := readLine(r)
		if err != nil {
			return httpResponse{}, err
		}
		rawHeader.WriteString(line + "\r\n")
		if line == "" {
			break
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key := canonicalHeader(strings.TrimSpace(name))
		header[key] = append(header[key], strings.TrimSpace(value))
	}
	return httpResponse{
		StatusLine: statusLine,
		Code:       code,
		Header:     header,
		RawHeader:  []byte(rawHeader.String()),
	}, nil
}

func parseStatusCode(line string) int {
	if strings.HasPrefix(line, "SOURCETABLE ") {
		parts := strings.SplitN(line, " ", 3)
		if len(parts) >= 2 {
			var code int
			if _, err := fmt.Sscanf(parts[1], "%d", &code); err == nil {
				return code
			}
		}
		return 200
	}
	if strings.HasPrefix(line, "ICY ") {
		parts := strings.SplitN(line, " ", 3)
		if len(parts) >= 2 {
			var code int
			if _, err := fmt.Sscanf(parts[1], "%d", &code); err == nil {
				return code
			}
		}
		return 200
	}
	parts := strings.SplitN(line, " ", 3)
	if len(parts) >= 2 {
		var code int
		if _, err := fmt.Sscanf(parts[1], "%d", &code); err == nil {
			return code
		}
	}
	return 0
}

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func canonicalHeader(name string) string {
	parts := strings.Split(strings.ToLower(name), "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "-")
}

func transferChunked(h map[string][]string) bool {
	for _, v := range h["Transfer-Encoding"] {
		for _, part := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), "chunked") {
				return true
			}
		}
	}
	return false
}

func buildGET(requestURI, hostHeader string, headers map[string]string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "GET %s HTTP/1.1\r\n", requestURI)
	fmt.Fprintf(&b, "Host: %s\r\n", hostHeader)
	fmt.Fprintf(&b, "Connection: close\r\n")
	for _, key := range sortedHeaderKeys(headers) {
		fmt.Fprintf(&b, "%s: %s\r\n", key, headers[key])
	}
	b.WriteString("\r\n")
	return b.String()
}

// FormatErrorResponse builds bytes to send to the client for an upstream error.
func FormatErrorResponse(er *ErrorResponse) []byte {
	if len(er.Raw) > 0 {
		return er.Raw
	}
	var b strings.Builder
	if er.StatusLine != "" {
		b.WriteString(er.StatusLine + "\r\n")
	} else {
		b.WriteString("HTTP/1.1 502 Bad Gateway\r\n")
	}
	for k, vals := range er.Header {
		for _, v := range vals {
			fmt.Fprintf(&b, "%s: %s\r\n", k, v)
		}
	}
	if len(er.Body) > 0 {
		fmt.Fprintf(&b, "Content-Length: %d\r\n", len(er.Body))
	}
	b.WriteString("\r\n")
	b.Write(er.Body)
	return []byte(b.String())
}

type bufConn struct {
	net.Conn
	reader *bufio.Reader
}

func (b *bufConn) Read(p []byte) (int, error) {
	return b.reader.Read(p)
}
