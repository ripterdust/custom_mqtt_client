package server

import (
  "net/http"
  "net/http/httptest"
  "strings"
  "testing"

  "github.com/gin-gonic/gin"
  "github.com/ripterdust/custom_mqtt_client.git/pkg/broker"
)

func TestValidateMessage(t *testing.T) {
  cases := []struct {
    name    string
    topic   string
    content string
    valid   bool
  }{
    {"valid", "orders.v1_eu-west", "hello", true},
    {"empty name", "", "x", false},
    {"empty content", "test", "", false},
    {"path traversal", "../../etc/passwd", "x", false},
    {"dots only", "..", "x", false},
    {"slash", "a/b", "x", false},
    {"control character", "a\nb\u0007", "x", false},
    {"space", "a b", "x", false},
    {"name at limit", strings.Repeat("a", maxNameLength), "x", true},
    {"name over limit", strings.Repeat("a", maxNameLength+1), "x", false},
    {"1 MB name", strings.Repeat("a", 1000000), "x", false},
    {"content at limit", "test", strings.Repeat("a", maxContentBytes), true},
    {"content over limit", "test", strings.Repeat("a", maxContentBytes+1), false},
  }

  for _, c := range cases {
    t.Run(c.name, func(t *testing.T) {
      err := validateMessage(sendMessageRequest{Name: c.topic, Content: c.content})
      if (err == nil) != c.valid {
        t.Fatalf("valid=%v, got error: %v", c.valid, err)
      }
    })
  }
}

func sendRouter() *gin.Engine {
  gin.SetMode(gin.TestMode)
  s := NewServer(broker.NewBroker())
  r := gin.New()
  r.POST("/send", s.handleSendMessage)
  return r
}

func post(r *gin.Engine, body string) *httptest.ResponseRecorder {
  req := httptest.NewRequest(http.MethodPost, "/send", strings.NewReader(body))
  req.Header.Set("Content-Type", "application/json")
  w := httptest.NewRecorder()
  r.ServeHTTP(w, req)
  return w
}

func TestHandleSendMessageRejectsInvalidInput(t *testing.T) {
  r := sendRouter()
  bodies := []string{
    `{"name":"","content":""}`,
    `{"name":"../../etc/passwd","content":"x"}`,
    `{"name":"` + strings.Repeat("a", 1000000) + `","content":"x"}`,
  }

  for _, body := range bodies {
    if w := post(r, body); w.Code != http.StatusBadRequest {
      t.Fatalf("expected 400, got %d for body of %d bytes", w.Code, len(body))
    }
  }
}

func TestHandleSendMessageAcceptsValidInput(t *testing.T) {
  if w := post(sendRouter(), `{"name":"test","content":"secreto"}`); w.Code != http.StatusOK {
    t.Fatalf("expected 200, got %d", w.Code)
  }
}
