package proxy

import (
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"tidepool/internal/logging"
)

// Forwarder handles upstream request forwarding
type Forwarder struct {
	transport *http.Transport
	logger    *logging.ModuleLogger
	getToken  func() string
}

// NewForwarder creates a new request forwarder
func NewForwarder(getToken func() string) *Forwarder {
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &Forwarder{
		transport: transport,
		logger:    logging.NewModuleLogger("proxy"),
		getToken:  getToken,
	}
}

// Forward performs a standard request forward
func (f *Forwarder) Forward(w http.ResponseWriter, r *http.Request) {
	// Build upstream URL
	targetURL := f.buildTargetURL(r)

	// Create upstream request
	upReq, err := http.NewRequest(r.Method, targetURL, r.Body)
	if err != nil {
		http.Error(w, "Failed to create upstream request", http.StatusBadGateway)
		return
	}

	// Copy headers
	for k, v := range r.Header {
		upReq.Header[k] = v
	}

	// Inject auth token
	if token := f.getToken(); token != "" {
		upReq.Header.Set("Authorization", "Bearer "+token)
	}

	// Add forwarding headers
	if clientIP, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		upReq.Header.Set("X-Forwarded-For", clientIP)
	}

	// Execute request
	resp, err := f.transport.RoundTrip(upReq)
	if err != nil {
		f.logger.Error("Upstream request failed: %v", err)
		http.Error(w, "Upstream connection failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for k, v := range resp.Header {
		for _, vv := range v {
			w.Header().Add(k, vv)
		}
	}
	w.WriteHeader(resp.StatusCode)

	// Check if SSE/chunked - use streaming
	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "text/event-stream") || resp.Header.Get("Transfer-Encoding") == "chunked" {
		f.streamResponse(w, resp.Body)
	} else {
		io.Copy(w, resp.Body)
	}
}

// ForwardSSE performs SSE stream forwarding with flushing
func (f *Forwarder) ForwardSSE(w http.ResponseWriter, r *http.Request) {
	f.Forward(w, r) // Same logic, Forward already handles SSE detection
}

func (f *Forwarder) streamResponse(w http.ResponseWriter, body io.Reader) {
	flusher, canFlush := w.(http.Flusher)
	buf := make([]byte, 4096)
	for {
		n, err := body.Read(buf)
		if n > 0 {
			w.Write(buf[:n])
			if canFlush {
				flusher.Flush()
			}
		}
		if err != nil {
			break
		}
	}
}

func (f *Forwarder) buildTargetURL(r *http.Request) string {
	scheme := "https"
	host := r.Host
	if host == "" {
		host = r.URL.Host
	}
	if host == "" {
		host = "center.qoder.sh"
	}
	return scheme + "://" + host + r.URL.Path
}