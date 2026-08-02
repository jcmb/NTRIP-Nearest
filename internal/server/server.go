package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/gkirk/NTRIP-Nearest/internal/config"
	ntripproto "github.com/gkirk/NTRIP-Nearest/internal/ntrip"
	"github.com/gkirk/NTRIP-Nearest/internal/nmea"
	"github.com/gkirk/NTRIP-Nearest/internal/registry"
	"github.com/gkirk/NTRIP-Nearest/internal/selection"
	"github.com/gkirk/NTRIP-Nearest/internal/upstream"
	ntrip "github.com/peinser/go-ntrip"
)

// Server accepts NTRIP client connections.
type Server struct {
	cfg        config.Config
	reg        *registry.Registry
	upstream   *upstream.Client
	logger     *slog.Logger
	listenAddr string
	logWire    bool
}

func New(cfg config.Config, reg *registry.Registry, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		cfg:        cfg,
		reg:        reg,
		upstream: &upstream.Client{
			BaseURL:      cfg.UpstreamBaseURL,
			UserAgent:    cfg.UserAgent,
			DialTimeout:  10 * time.Second,
			Logger:       logger,
			LogWire:      cfg.VerboseLevel >= 2,
		},
		logger:     logger,
		listenAddr: cfg.ListenAddr,
		logWire:    cfg.VerboseLevel >= 2,
	}
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	network, addr := resolveListenAddr(s.listenAddr)
	ln, err := net.Listen(network, addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	s.logger.Info("ntrip listening", "network", network, "addr", addr, "configured", s.listenAddr)

	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			s.logger.Warn("accept error", "error", err)
			continue
		}
		go s.handleConn(ctx, conn)
	}
}

func (s *Server) handleConn(rootCtx context.Context, conn net.Conn) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	reader := bufio.NewReaderSize(conn, 32*1024)
	req, err := ntripproto.ReadRequest(reader)
	if err != nil {
		s.logger.Warn("client request parse failed", "remote", remote, "error", err)
		return
	}

	s.logIncoming(conn, remote, req)

	if req.Method != "GET" {
		s.logger.Warn("client rejected", "remote", remote, "reason", "method not supported", "method", req.Method)
		ntripproto.WriteError(conn, 501, "Not Implemented", req.IsV1)
		return
	}

	path := req.Path
	if isSourcetablePath(path) {
		s.handleSourcetable(rootCtx, conn, req, remote, path)
		return
	}

	sessionID := fmt.Sprintf("%s-%d", remote, time.Now().UnixNano())
	ctx, cancel := context.WithCancel(rootCtx)
	defer cancel()

	if s.isVirtualNearest(req.Mountpoint) {
		s.logger.Info("nearest mode selected",
			"remote", remote,
			"user", req.Username,
			"mountpoint", req.Mountpoint,
			"upstream", s.cfg.UpstreamBaseURL,
		)
		s.runNearest(ctx, conn, reader, req, sessionID, remote)
		return
	}
	s.logger.Info("passthrough mode selected",
		"remote", remote,
		"user", req.Username,
		"mountpoint", req.Mountpoint,
		"upstream", s.cfg.UpstreamBaseURL,
	)
	s.runPassthrough(ctx, conn, reader, req, sessionID, remote)
}

func (s *Server) isVirtualNearest(mountpoint string) bool {
	match := isVirtualNearestMount(mountpoint)
	if !match {
		s.logger.Debug("mountpoint is not virtual nearest",
			"requested", mountpoint,
			"accepted", virtualNearestNames,
		)
	}
	return match
}

func (s *Server) logIncoming(conn net.Conn, remote string, req ntripproto.Request) {
	hasAuth := req.Username != "" || req.Password != ""
	s.logger.Info("client connected",
		"remote", remote,
		"local", conn.LocalAddr().String(),
		"mountpoint", req.Mountpoint,
		"path", req.Path,
		"method", req.Method,
		"user", req.Username,
		"has_auth", hasAuth,
		"ntrip_v1", req.IsV1,
		"has_ntrip_gga", req.NtripGGA != "",
	)

	s.logger.Debug("client inbound HTTP exact",
		"remote", remote,
		"local", conn.LocalAddr().String(),
		"header_bytes", len(req.RawHeader),
		"body_prefix_bytes", len(req.BodyPrefix),
		"request", req.FormatForLog(),
	)
	if s.logWire {
		s.logger.Debug("client inbound HTTP wire",
			"remote", remote,
			"wire", req.WirePreview(),
		)
	}

	for key, vals := range req.Headers {
		for _, val := range vals {
			if strings.EqualFold(key, "Authorization") {
				continue
			}
			s.logger.Debug("client inbound header",
				"remote", remote,
				"name", key,
				"value", val,
			)
		}
	}
	if req.NtripGGA != "" {
		s.logger.Debug("client inbound Ntrip-GGA", "remote", remote, "gga", req.NtripGGA)
	}
	if len(req.BodyPrefix) > 0 {
		attrs := []any{
			"remote", remote,
			"bytes", len(req.BodyPrefix),
			"preview", strings.TrimSpace(string(req.BodyPrefix)),
		}
		if s.logWire {
			attrs = append(attrs, "wire", strings.ReplaceAll(string(req.BodyPrefix), "\r", "\\r"))
		}
		s.logger.Debug("client inbound body prefix", attrs...)
	}
}

func (s *Server) logUpstreamOK(op, path string, attrs ...any) {
	args := []any{"op", op, "upstream_path", path}
	args = append(args, attrs...)
	s.logger.Info("upstream success", args...)
}

func (s *Server) logUpstreamFail(op, path string, er *upstream.ErrorResponse, err error, attrs ...any) {
	args := []any{"op", op, "upstream_path", path}
	if er != nil {
		args = append(args, "status", er.StatusLine, "http_code", er.Code)
		if len(er.Body) > 0 && len(er.Body) < 256 {
			args = append(args, "body", strings.TrimSpace(string(er.Body)))
		}
	}
	if err != nil {
		args = append(args, "error", err)
	}
	args = append(args, attrs...)
	s.logger.Warn("upstream failed", args...)
}

func (s *Server) forwardUpstreamError(conn net.Conn, req ntripproto.Request, er *upstream.ErrorResponse, remote, op, path string) {
	s.logUpstreamFail(op, path, er, nil)
	_, _ = conn.Write(upstream.FormatErrorResponse(er))
}

func (s *Server) handleSourcetable(ctx context.Context, conn net.Conn, req ntripproto.Request, remote, path string) {
	cred := upstream.Credentials{Username: req.Username, Password: req.Password}
	hasAuth := cred.Username != "" || cred.Password != ""
	upstreamPath := sourcetableUpstreamPath(path, hasAuth)

	s.logger.Info("client sourcetable upstream fetch",
		"remote", remote,
		"user", cred.Username,
		"client_path", path,
		"upstream_path", upstreamPath,
	)

	body, er, err := s.upstream.FetchRaw(ctx, upstreamPath, cred, req.Headers)
	if err != nil {
		s.logUpstreamFail("sourcetable", upstreamPath, nil, err, "remote", remote, "user", cred.Username)
		ntripproto.WriteError(conn, 502, "Upstream sourcetable error", req.IsV1)
		return
	}
	if er != nil {
		s.forwardUpstreamError(conn, req, er, remote, "sourcetable", upstreamPath)
		return
	}

	merged := mergeSourcetableWithNearest(string(body), s.virtualNearestSTRLine(s.sourcetablePositionUser(body, cred)))
	s.logUpstreamOK("sourcetable", upstreamPath,
		"remote", remote,
		"user", cred.Username,
		"upstream_bytes", len(body),
		"merged_bytes", len(merged),
		"added_mountpoint", s.cfg.VirtualMount,
	)

	if err := ntripproto.WriteSourcetableResponse(conn, merged, req.IsV1); err != nil {
		s.logger.Warn("sourcetable write error", "remote", remote, "error", err)
	}
}

func (s *Server) virtualNearestSTRLine(username string) string {
	lat, lon := 0.0, 0.0
	if pos, ok := s.reg.UserPosition(username); ok {
		lat = pos.Latitude
		lon = pos.Longitude
	}
	return fmt.Sprintf("STR;%s;Nearest Base Auto;CMRx;;2;GPS;;USA;%.2f;%.2f;1;0;NTRIP-Nearest;none;B;N;500;Auto-select nearest base",
		s.cfg.VirtualMount, lat, lon)
}

func (s *Server) sourcetablePositionUser(body []byte, cred upstream.Credentials) string {
	if !upstream.AuthorizedSourcetable(body, cred) {
		return ""
	}
	return cred.Username
}

func (s *Server) recordUserPosition(username string, lat, lon float64) {
	s.reg.RecordUserPosition(username, lat, lon)
}

func (s *Server) runPassthrough(ctx context.Context, conn net.Conn, reader *bufio.Reader, req ntripproto.Request, sessionID, remote string) {
	cred := upstream.Credentials{Username: req.Username, Password: req.Password}
	path := req.Path
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	s.logger.Info("passthrough upstream connect", "remote", remote, "user", req.Username, "upstream_path", path)

	stream, er, err := s.upstream.ConnectPassthrough(ctx, cred, path, req.Headers)
	if err != nil {
		s.logUpstreamFail("passthrough", path, nil, err, "remote", remote, "user", req.Username)
		return
	}
	if er != nil {
		s.forwardUpstreamError(conn, req, er, remote, "passthrough", path)
		return
	}
	defer stream.Close()

	s.logUpstreamOK("passthrough", path, "remote", remote, "user", req.Username, "mountpoint", req.Mountpoint)

	s.reg.Register(registry.RoverState{
		ID:          sessionID,
		RemoteAddr:  remote,
		Username:    req.Username,
		Mode:        "passthrough",
		Mountpoint:  req.Mountpoint,
		ConnectedAt: time.Now(),
	})
	defer s.reg.Unregister(sessionID)

	if err := ntripproto.WriteStreamOK(conn, req.IsV1); err != nil {
		return
	}

	var clientW io.Writer = conn
	var chunked *ntripproto.ChunkedWriter
	if !req.IsV1 {
		chunked = ntripproto.NewChunkedWriter(conn)
		clientW = chunked
	}

	done := make(chan error, 2)
	go func() {
		_, err := io.Copy(clientW, stream)
		if chunked != nil {
			chunked.Close()
		}
		done <- err
	}()
	go func() {
		done <- s.pumpClientGGA(ctx, reader, stream, nil, sessionID, remote, cred, false)
	}()

	select {
	case <-ctx.Done():
	case err := <-done:
		if err != nil && !isClosed(err) {
			s.logger.Debug("passthrough stream ended", "error", err)
		}
	}
}

func (s *Server) runNearest(ctx context.Context, conn net.Conn, reader *bufio.Reader, req ntripproto.Request, sessionID, remote string) {
	cred := upstream.Credentials{Username: req.Username, Password: req.Password}
	sourcetablePath := "/"

	if cred.Username == "" && cred.Password == "" {
		s.logger.Warn("nearest rejected", "remote", remote, "reason", "missing credentials")
		ntripproto.WriteError(conn, 401, "Unauthorized", req.IsV1)
		return
	}

	s.logger.Info("nearest sourcetable fetch", "remote", remote, "user", cred.Username, "upstream_path", sourcetablePath)

	table, er, err := s.upstream.FetchSourcetable(ctx, cred, req.Headers)
	if err != nil {
		s.logUpstreamFail("sourcetable", sourcetablePath, nil, err, "remote", remote, "user", cred.Username)
		ntripproto.WriteError(conn, 502, "Upstream sourcetable error", req.IsV1)
		return
	}
	if er != nil {
		s.forwardUpstreamError(conn, req, er, remote, "sourcetable", sourcetablePath)
		return
	}

	s.logUpstreamOK("sourcetable", sourcetablePath, "remote", remote, "user", cred.Username, "streams", len(table.Streams))

	pos, err := s.waitForGGA(ctx, conn, reader, req, remote)
	if err != nil {
		s.logger.Warn("nearest gga wait failed", "remote", remote, "user", cred.Username, "error", err)
		return
	}

	s.logger.Info("nearest gga received",
		"remote", remote,
		"user", cred.Username,
		"latitude", pos.Latitude,
		"longitude", pos.Longitude,
	)
	s.recordUserPosition(cred.Username, pos.Latitude, pos.Longitude)

	streamEntry, distM, ok := selection.SelectNearest(table.Streams, pos.Latitude, pos.Longitude, cred.Username)
	if !ok {
		s.logger.Warn("nearest no base", "remote", remote, "user", cred.Username)
		ntripproto.WriteError(conn, 404, "No base station found", req.IsV1)
		return
	}

	upstreamPath := "/" + streamEntry.Mountpoint
	s.logger.Info("nearest upstream connect",
		"remote", remote,
		"user", cred.Username,
		"selected_mountpoint", streamEntry.Mountpoint,
		"selected_format", streamEntry.Format,
		"distance_m", distM,
		"upstream_path", upstreamPath,
	)

	extra := map[string]string{}
	if pos.Sentence != "" {
		extra["Ntrip-GGA"] = pos.Sentence
	}

	stream, er, err := s.upstream.ConnectMountpoint(ctx, cred, streamEntry.Mountpoint, req.Headers, extra)
	if err != nil {
		s.logUpstreamFail("mountpoint", upstreamPath, nil, err, "remote", remote, "user", cred.Username, "mountpoint", streamEntry.Mountpoint)
		return
	}
	if er != nil {
		s.forwardUpstreamError(conn, req, er, remote, "mountpoint", upstreamPath)
		return
	}

	s.logUpstreamOK("mountpoint", upstreamPath,
		"remote", remote,
		"user", cred.Username,
		"mountpoint", streamEntry.Mountpoint,
		"format", streamEntry.Format,
		"distance_m", distM,
	)

	s.reg.Register(registry.RoverState{
		ID:          sessionID,
		RemoteAddr:  remote,
		Username:    req.Username,
		Mode:        s.cfg.VirtualMount,
		Mountpoint:  streamEntry.Mountpoint,
		Latitude:    pos.Latitude,
		Longitude:   pos.Longitude,
		DistanceM:   distM,
		ConnectedAt: time.Now(),
	})
	defer s.reg.Unregister(sessionID)

	if err := ntripproto.WriteStreamOK(conn, req.IsV1); err != nil {
		stream.Close()
		return
	}

	ns := &nearestSession{
		server:         s,
		ctx:            ctx,
		conn:           conn,
		reader:         reader,
		req:            req,
		cred:           cred,
		sessionID:      sessionID,
		table:          table,
		stream:         stream,
		mountpoint:     streamEntry.Mountpoint,
		selectionLat:   pos.Latitude,
		selectionLon:   pos.Longitude,
		roverLat:       pos.Latitude,
		roverLon:       pos.Longitude,
		lastGGA:        pos.Sentence,
		distanceM:      distM,
	}
	s.logger.Info("nearest stream active",
		"remote", remote,
		"user", cred.Username,
		"mountpoint", streamEntry.Mountpoint,
	)

	ns.run()
}

type nearestSession struct {
	server       *Server
	ctx          context.Context
	conn         net.Conn
	reader       *bufio.Reader
	req          ntripproto.Request
	cred         upstream.Credentials
	sessionID    string
	table        ntrip.Sourcetable
	stream       *upstream.Stream
	mountpoint   string
	selectionLat float64
	selectionLon float64
	roverLat     float64
	roverLon     float64
	lastGGA      string
	distanceM    float64
	streamMu     sync.Mutex
}

func (ns *nearestSession) run() {
	defer ns.stream.Close()

	var clientW io.Writer = ns.conn
	var chunked *ntripproto.ChunkedWriter
	if !ns.req.IsV1 {
		chunked = ntripproto.NewChunkedWriter(ns.conn)
		clientW = chunked
	}

	done := make(chan error, 2)
	go func() {
		done <- ns.relayUpstream(clientW)
	}()
	go func() {
		done <- ns.server.pumpClientGGA(ns.ctx, ns.reader, ns.stream, ns, ns.sessionID, ns.conn.RemoteAddr().String(), ns.cred, true)
	}()

	select {
	case <-ns.ctx.Done():
	case err := <-done:
		if err != nil && !isClosed(err) {
			ns.server.logger.Debug("nearest stream ended", "error", err)
		}
	}
	if chunked != nil {
		chunked.Close()
	}
}

func (ns *nearestSession) relayUpstream(clientW io.Writer) error {
	buf := make([]byte, 32*1024)
	var total int64
	for {
		ns.streamMu.Lock()
		st := ns.stream
		ns.streamMu.Unlock()
		if st == nil {
			return io.EOF
		}
		n, err := st.Read(buf)
		if n > 0 {
			if total == 0 {
				ns.server.logger.Info("nearest first upstream data",
					"session", ns.sessionID,
					"bytes", n,
					"mountpoint", ns.mountpoint,
				)
			}
			total += int64(n)
			if _, werr := clientW.Write(buf[:n]); werr != nil {
				return werr
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) || isClosed(err) {
				ns.server.logger.Debug("nearest upstream read ended",
					"session", ns.sessionID,
					"total_bytes", total,
					"error", err,
				)
				ns.streamMu.Lock()
				current := ns.stream
				ns.streamMu.Unlock()
				if current != st {
					continue
				}
			}
			return err
		}
	}
}

func (ns *nearestSession) onGGA(pos nmea.Position) {
	ns.roverLat = pos.Latitude
	ns.roverLon = pos.Longitude
	ns.lastGGA = pos.Sentence
	ns.server.recordUserPosition(ns.cred.Username, pos.Latitude, pos.Longitude)
	ns.server.reg.Update(ns.sessionID, ns.mountpoint, pos.Latitude, pos.Longitude, ns.distanceM)

	moved := ntrip.DistanceMeters(ns.selectionLat, ns.selectionLon, pos.Latitude, pos.Longitude)
	if moved < ns.server.cfg.ReselectDistM {
		return
	}

	entry, distM, ok := selection.SelectNearest(ns.table.Streams, pos.Latitude, pos.Longitude, ns.cred.Username)
	if !ok || entry.Mountpoint == ns.mountpoint {
		return
	}

	ns.server.logger.Info("reselecting mountpoint",
		"session", ns.sessionID,
		"from", ns.mountpoint,
		"to", entry.Mountpoint,
		"moved_m", moved,
	)

	extra := map[string]string{}
	if pos.Sentence != "" {
		extra["Ntrip-GGA"] = pos.Sentence
	}
	newStream, er, err := ns.server.upstream.ConnectMountpoint(ns.ctx, ns.cred, entry.Mountpoint, ns.req.Headers, extra)
	if err != nil || er != nil {
		ns.server.logUpstreamFail("reselect", "/"+entry.Mountpoint, er, err, "session", ns.sessionID, "mountpoint", entry.Mountpoint)
		return
	}
	ns.server.logUpstreamOK("reselect", "/"+entry.Mountpoint, "session", ns.sessionID, "mountpoint", entry.Mountpoint)
	if pos.Sentence != "" {
		_ = newStream.WriteGGA(pos.Sentence)
	}

	ns.streamMu.Lock()
	old := ns.stream
	ns.stream = newStream
	ns.mountpoint = entry.Mountpoint
	ns.selectionLat = pos.Latitude
	ns.selectionLon = pos.Longitude
	ns.distanceM = distM
	ns.streamMu.Unlock()
	if old != nil {
		old.Close()
	}
	ns.server.reg.Update(ns.sessionID, entry.Mountpoint, pos.Latitude, pos.Longitude, distM)
}

func (s *Server) pumpClientGGA(ctx context.Context, reader *bufio.Reader, stream *upstream.Stream, nearest *nearestSession, sessionID, remote string, cred upstream.Credentials, allowReselect bool) error {
	writeGGA := func(sentence string) {
		if sentence == "" {
			return
		}
		if nearest != nil {
			nearest.streamMu.Lock()
			st := nearest.stream
			nearest.streamMu.Unlock()
			if st != nil {
				_ = st.WriteGGA(sentence)
			}
		} else if stream != nil {
			_ = stream.WriteGGA(sentence)
		}
	}

	lineReader := func(line string) {
		if !nmea.IsGGA(line) {
			return
		}
		pos, err := nmea.ParseGGA(line)
		if err != nil {
			return
		}
		writeGGA(pos.Sentence)
		s.recordUserPosition(cred.Username, pos.Latitude, pos.Longitude)
		if nearest != nil && allowReselect {
			nearest.onGGA(pos)
		} else if nearest == nil {
			s.reg.Update(sessionID, "", pos.Latitude, pos.Longitude, 0)
		}
	}

	for {
		if deadline, ok := ctx.Deadline(); ok {
			_ = reader.Buffered()
			_ = deadline
		}
		line, err := readLineWithContext(ctx, reader)
		if err != nil {
			return err
		}
		if line != "" {
			s.logger.Debug("client inbound line", "remote", remote, "session", sessionID, "line", line)
		}
		lineReader(line)
	}
}

func (s *Server) waitForGGA(ctx context.Context, conn net.Conn, reader *bufio.Reader, req ntripproto.Request, remote string) (nmea.Position, error) {
	if req.NtripGGA != "" {
		s.logger.Debug("nearest gga from Ntrip-GGA header", "remote", remote, "gga", req.NtripGGA)
		pos, err := nmea.ParseGGA(req.NtripGGA)
		if err == nil {
			return pos, nil
		}
		s.logger.Warn("nearest invalid Ntrip-GGA header", "error", err, "gga", req.NtripGGA)
	}

	s.logger.Info("nearest waiting for GGA", "remote", remote, "timeout", s.cfg.GGATimeout.String())

	deadline := time.Now().Add(s.cfg.GGATimeout)
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()

	type result struct {
		pos nmea.Position
		err error
	}
	ch := make(chan result, 1)
	go func() {
		for {
			line, err := readLineWithContext(ctx, reader)
			if err != nil {
				ch <- result{err: err}
				return
			}
			if line != "" {
				s.logger.Debug("client inbound line while waiting for GGA", "remote", remote, "line", line)
			}
			if !nmea.IsGGA(line) {
				continue
			}
			pos, err := nmea.ParseGGA(line)
			if err != nil {
				continue
			}
			ch <- result{pos: pos}
			return
		}
	}()

	select {
	case <-ctx.Done():
		return nmea.Position{}, ctx.Err()
	case <-timer.C:
		return nmea.Position{}, fmt.Errorf("gga timeout")
	case res := <-ch:
		if res.err != nil {
			return nmea.Position{}, res.err
		}
		return res.pos, nil
	}
}

func readLineWithContext(ctx context.Context, r *bufio.Reader) (string, error) {
	type lineResult struct {
		line string
		err  error
	}
	ch := make(chan lineResult, 1)
	go func() {
		line, err := r.ReadString('\n')
		if err != nil {
			ch <- lineResult{err: err}
			return
		}
		ch <- lineResult{line: strings.TrimRight(line, "\r\n")}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case res := <-ch:
		return res.line, res.err
	}
}

func isClosed(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
		return true
	}
	var op *net.OpError
	if errors.As(err, &op) {
		return true
	}
	return strings.Contains(err.Error(), "use of closed network connection")
}
