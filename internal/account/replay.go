package account

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"sync"

	"tidepool/internal/logging"
)

// ReplayManager handles SSE request replay during account switches
type ReplayManager struct {
	logger *logging.ModuleLogger
	mu     sync.Mutex
}

// CachedRequest stores original request data for replay
type CachedRequest struct {
	Method  string
	URL     string
	Headers http.Header
	Body    []byte
}

// NewReplayManager creates a new replay manager
func NewReplayManager() *ReplayManager {
	return &ReplayManager{
		logger: logging.NewModuleLogger("replay"),
	}
}

// CacheRequest copies the request data for later replay
func (r *ReplayManager) CacheRequest(req *http.Request) (*CachedRequest, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var body []byte
	if req.Body != nil {
		var err error
		body, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, fmt.Errorf("read request body: %w", err)
		}
		// Restore body for original request
		req.Body = io.NopCloser(bytes.NewReader(body))
	}

	cached := &CachedRequest{
		Method:  req.Method,
		URL:     req.URL.String(),
		Headers: req.Header.Clone(),
		Body:    body,
	}

	return cached, nil
}

// Replay sends the cached request with a new token and streams response to the client
func (r *ReplayManager) Replay(cached *CachedRequest, newToken string, w http.ResponseWriter) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.logger.Info("POST %s -> replaying with new account (stream)", cached.URL)

	// Build new request
	var bodyReader io.Reader
	if cached.Body != nil {
		bodyReader = bytes.NewReader(cached.Body)
	}

	req, err := http.NewRequest(cached.Method, cached.URL, bodyReader)
	if err != nil {
		return fmt.Errorf("create replay request: %w", err)
	}

	// Copy original headers
	for k, v := range cached.Headers {
		req.Header[k] = v
	}

	// Override with new token
	req.Header.Set("Authorization", "Bearer "+newToken)

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("replay request failed: %w", err)
	}
	defer resp.Body.Close()

	// Copy response headers
	for k, v := range resp.Header {
		for _, vv := range v {
			w.Header().Add(k, vv)
		}
	}
	w.WriteHeader(resp.StatusCode)

	// Stream response with flushing
	flusher, canFlush := w.(http.Flusher)
	buf := make([]byte, 4096)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			_, writeErr := w.Write(buf[:n])
			if writeErr != nil {
				return writeErr
			}
			if canFlush {
				flusher.Flush()
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return readErr
		}
	}

	return nil
}