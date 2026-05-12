package realtime

import (
	"fmt"
	"net/url"
	"strings"
)

// BuildRealtimeWebSocketURL returns the Phoenix Realtime WebSocket URL for a Supabase project base URL.
// supabaseBaseURL is the REST project URL, for example https://<project-ref>.supabase.co or http://127.0.0.1:54321 for local CLI.
// Query parameters apikey, log_level, and vsn are set or merged with any existing query on the input URL.
func BuildRealtimeWebSocketURL(supabaseBaseURL string, apiKey string) (string, error) {
	raw := strings.TrimSpace(supabaseBaseURL)
	if raw == "" {
		return "", fmt.Errorf("supabase URL is empty")
	}
	u, err := url.Parse(strings.TrimSuffix(raw, "/"))
	if err != nil {
		return "", fmt.Errorf("parse supabase URL: %w", err)
	}
	switch u.Scheme {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	case "ws", "wss":
	default:
		return "", fmt.Errorf("unsupported URL scheme %q (use http, https, ws, or wss)", u.Scheme)
	}
	switch p := strings.TrimSuffix(u.Path, "/"); {
	case p == "":
		u.Path = "/realtime/v1/websocket"
	case strings.HasSuffix(p, "/realtime/v1/websocket"):
		u.Path = p
	default:
		return "", fmt.Errorf("supabase URL must be the project base (empty path), got path %q", u.Path)
	}
	q := u.Query()
	q.Set("apikey", apiKey)
	q.Set("log_level", "info")
	q.Set("vsn", "1.0.0")
	u.RawQuery = q.Encode()
	return u.String(), nil
}
