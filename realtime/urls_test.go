package realtime

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildRealtimeWebSocketURL_CloudHTTPS(t *testing.T) {
	got, err := BuildRealtimeWebSocketURL("https://abcd.supabase.co", "k1")
	require.NoError(t, err)
	u, err := url.Parse(got)
	require.NoError(t, err)
	assert.Equal(t, "wss", u.Scheme)
	assert.Equal(t, "abcd.supabase.co", u.Host)
	assert.Equal(t, "/realtime/v1/websocket", u.Path)
	assert.Equal(t, "k1", u.Query().Get("apikey"))
	assert.Equal(t, "info", u.Query().Get("log_level"))
	assert.Equal(t, "1.0.0", u.Query().Get("vsn"))
}

func TestBuildRealtimeWebSocketURL_LocalHTTP(t *testing.T) {
	got, err := BuildRealtimeWebSocketURL("http://127.0.0.1:54321", "local-anon")
	require.NoError(t, err)
	u, err := url.Parse(got)
	require.NoError(t, err)
	assert.Equal(t, "ws", u.Scheme)
	assert.Equal(t, "127.0.0.1:54321", u.Host)
	assert.Equal(t, "/realtime/v1/websocket", u.Path)
	assert.Equal(t, "local-anon", u.Query().Get("apikey"))
}

func TestBuildRealtimeWebSocketURL_TrailingSlash(t *testing.T) {
	got1, err := BuildRealtimeWebSocketURL("http://127.0.0.1:54321/", "k")
	require.NoError(t, err)
	got2, err := BuildRealtimeWebSocketURL("http://127.0.0.1:54321", "k")
	require.NoError(t, err)
	assert.Equal(t, got2, got1)
}

func TestBuildRealtimeWebSocketURL_AlreadyWebsocketPath(t *testing.T) {
	got, err := BuildRealtimeWebSocketURL("ws://127.0.0.1:54321/realtime/v1/websocket", "k")
	require.NoError(t, err)
	assert.Contains(t, got, "ws://127.0.0.1:54321/realtime/v1/websocket")
	assert.Contains(t, got, "apikey=k")
}

func TestBuildRealtimeWebSocketURL_Errors(t *testing.T) {
	_, err := BuildRealtimeWebSocketURL("", "k")
	assert.Error(t, err)
	_, err = BuildRealtimeWebSocketURL("ftp://x", "k")
	assert.Error(t, err)
	_, err = BuildRealtimeWebSocketURL("http://127.0.0.1:54321/wrong", "k")
	assert.Error(t, err)
}

func TestNewRealtimeClientFromSupabaseURL(t *testing.T) {
	c, err := NewRealtimeClientFromSupabaseURL("http://127.0.0.1:54321", "anon")
	require.NoError(t, err)
	require.NotNil(t, c)
	rc := c.(*RealtimeClient)
	assert.Contains(t, rc.config.URL, "ws://127.0.0.1:54321")
	assert.Equal(t, "anon", rc.config.APIKey)
}

func TestNewRealtimeClient_CloudURLMatchesBuild(t *testing.T) {
	ref, key := "myproj", "secret"
	c := NewRealtimeClient(ref, key).(*RealtimeClient)
	want, err := BuildRealtimeWebSocketURL("https://myproj.supabase.co", key)
	require.NoError(t, err)
	assert.Equal(t, want, c.config.URL)
}
