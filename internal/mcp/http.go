package mcp

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxRequestBytes = 64 << 10

// Streamable adapts one already-authorized backend. The caller must authenticate
// each request, intersect its scopes with live credentials and enforce HTTPS.
func Streamable(backend Backend, read, propose bool) http.Handler {
	if backend == nil {
		read, propose = false, false
	}
	s := server(backend, read, propose)
	transport := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return s }, &sdk.StreamableHTTPOptions{
		Stateless: true, JSONResponse: true, Logger: slog.New(slog.DiscardHandler), MaxRequestBodyBytes: maxRequestBytes,
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch {
		case r.URL.EscapedPath() != "/mcp":
			w.WriteHeader(http.StatusNotFound)
			return
		case !read && !propose:
			w.WriteHeader(http.StatusForbidden)
			return
		case r.Method != http.MethodPost:
			w.Header().Set("Allow", "POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		case r.URL.RawQuery != "" || r.URL.ForceQuery || len(r.Header.Values("Mcp-Session-Id")) != 0 || len(r.Header.Values("Last-Event-ID")) != 0:
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		// Inspect a single bounded SDK envelope. Even legacy clients may not
		// batch requests or open long-lived subscription streams.
		body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBytes+1))
		if len(body) > maxRequestBytes {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil || !allowedRPC(body) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		req := r.Clone(r.Context())
		req.Body = io.NopCloser(bytes.NewReader(body))
		// An MCP request must never forward its bearer credential to a tool.
		req.Header.Del("Authorization")
		out := &jsonReply{ResponseWriter: w}
		transport.ServeHTTP(out, req)
	})
}

func allowedRPC(data []byte) bool {
	msg, err := jsonrpc.DecodeMessage(data)
	req, ok := msg.(*jsonrpc.Request)
	if err != nil || !ok {
		return false
	}
	switch req.Method {
	case "initialize", "notifications/initialized", "server/discover", "ping", "tools/list", "tools/call":
		return true
	}
	return false
}

// The SDK writes a single JSON reply for these operations. Replace transport
// diagnostics (which may quote input) while preserving status and RPC error code.
type jsonReply struct {
	http.ResponseWriter
	failed bool
}

func (w *jsonReply) WriteHeader(code int) {
	w.Header().Set("Cache-Control", "no-store")
	w.failed = code >= 400
	w.ResponseWriter.WriteHeader(code)
}

func (w *jsonReply) Write(b []byte) (int, error) {
	w.Header().Set("Cache-Control", "no-store")
	if w.failed {
		return len(b), nil
	}
	var envelope struct {
		ID    json.RawMessage `json:"id"`
		Error *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if json.Unmarshal(b, &envelope) != nil {
		return 0, io.ErrUnexpectedEOF
	}
	if envelope.Error == nil {
		return w.ResponseWriter.Write(b)
	}
	safe, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": envelope.ID, "error": map[string]any{"code": envelope.Error.Code, "message": "request rejected"}})
	if err != nil {
		return 0, err
	}
	_, err = w.ResponseWriter.Write(safe)
	return len(b), err
}
