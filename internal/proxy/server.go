package proxy

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"tidepool/internal/config"
	"tidepool/internal/logging"
)

// ProxyServer is the core HTTP proxy server
type ProxyServer struct {
	config      *config.Settings
	interceptor *Interceptor
	forwarder   *Forwarder
	logger      *logging.ModuleLogger
	server      *http.Server
	getToken    func() string
}

// NewProxyServer creates a new proxy server
func NewProxyServer(cfg *config.Settings, getToken func() string) *ProxyServer {
	return &ProxyServer{
		config:      cfg,
		interceptor: NewInterceptor(),
		forwarder:   NewForwarder(getToken),
		logger:      logging.NewModuleLogger("proxy"),
		getToken:    getToken,
	}
}

// Start begins listening for proxy connections
func (s *ProxyServer) Start() error {
	addr := fmt.Sprintf("127.0.0.1:%d", s.config.ProxyPort)
	s.server = &http.Server{
		Addr:         addr,
		Handler:      s,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 0, // No write timeout for SSE streams
		IdleTimeout:  120 * time.Second,
	}
	s.logger.Info("Proxy server listening on %s", addr)
	return s.server.ListenAndServe()
}

// Stop gracefully shuts down the proxy server
func (s *ProxyServer) Stop() error {
	if s.server == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.logger.Info("Proxy server shutting down...")
	return s.server.Shutdown(ctx)
}

// ServeHTTP handles all incoming proxy requests
func (s *ProxyServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Handle CONNECT method (HTTPS tunneling)
	if r.Method == http.MethodConnect {
		s.handleConnect(w, r)
		return
	}

	// Check interception rules
	action, statusCode := s.interceptor.Check(r.Method, r.URL.Path)

	switch action {
	case ActionBlock:
		s.logger.Info("Blocked %s %s -> %d", r.Method, r.URL.Path, statusCode)
		w.WriteHeader(statusCode)
		return

	case ActionMonitor:
		s.logger.Info("%s %s -> monitoring SSE stream", r.Method, r.URL.Path)
		s.forwarder.ForwardSSE(w, r)
		return

	default: // ActionPass
		s.logger.Debug("%s %s -> forwarding", r.Method, r.URL.Path)
		s.forwarder.Forward(w, r)
	}
}

// handleConnect handles HTTPS CONNECT tunneling
func (s *ProxyServer) handleConnect(w http.ResponseWriter, r *http.Request) {
	targetConn, err := net.DialTimeout("tcp", r.Host, 10*time.Second)
	if err != nil {
		http.Error(w, "Failed to connect to target", http.StatusBadGateway)
		return
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		targetConn.Close()
		return
	}

	w.WriteHeader(http.StatusOK)
	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		targetConn.Close()
		return
	}

	// Bidirectional copy
	go func() {
		defer targetConn.Close()
		defer clientConn.Close()
		io.Copy(targetConn, clientConn)
	}()
	go func() {
		defer targetConn.Close()
		defer clientConn.Close()
		io.Copy(clientConn, targetConn)
	}()
}