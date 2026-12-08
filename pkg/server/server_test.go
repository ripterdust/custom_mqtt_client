package server

import (
  "net/http"
  "net/http/httptest"
  "strings"
  "testing"

  "github.com/gin-gonic/gin"
  "github.com/gorilla/websocket"
  "github.com/ripterdust/custom_mqtt_client.git/pkg/broker"
)

func dial(t *testing.T, origin string) (*websocket.Conn, *http.Response, error) {
  t.Helper()
  gin.SetMode(gin.TestMode)

  b := broker.NewBroker()
  b.Publish("test", "secreto")
  s := NewServer(b)

  r := gin.New()
  r.GET("/topics/:topicName", s.handleWebSocket)
  ts := httptest.NewServer(r)
  t.Cleanup(ts.Close)

  header := http.Header{}
  if origin != "" {
    header.Set("Origin", origin)
  }

  url := "ws" + strings.TrimPrefix(ts.URL, "http") + "/topics/test"
  return websocket.DefaultDialer.Dial(url, header)
}

func TestWebSocketRejectsForeignOrigin(t *testing.T) {
  conn, resp, err := dial(t, "https://evil.example")
  if err == nil {
    conn.Close()
    t.Fatal("expected the handshake to fail for a foreign origin")
  }
  if resp == nil || resp.StatusCode != http.StatusForbidden {
    t.Fatalf("expected 403, got %v", resp)
  }
}

func TestWebSocketAcceptsAllowedOrigin(t *testing.T) {
  conn, _, err := dial(t, "http://localhost:8080")
  if err != nil {
    t.Fatalf("expected allowed origin to connect: %v", err)
  }
  conn.Close()
}

func TestWebSocketAcceptsMissingOrigin(t *testing.T) {
  conn, _, err := dial(t, "")
  if err != nil {
    t.Fatalf("expected clients without Origin to connect: %v", err)
  }
  conn.Close()
}

func TestWebSocketHonorsAllowedOriginsEnv(t *testing.T) {
  t.Setenv("ALLOWED_ORIGINS", "https://app.example, https://admin.example")

  conn, _, err := dial(t, "https://admin.example")
  if err != nil {
    t.Fatalf("expected configured origin to connect: %v", err)
  }
  conn.Close()

  if conn, _, err := dial(t, "http://localhost:8080"); err == nil {
    conn.Close()
    t.Fatal("default origin must not be allowed once the env var is set")
  }
}
