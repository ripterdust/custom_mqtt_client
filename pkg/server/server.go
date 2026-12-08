package server

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/ripterdust/custom_mqtt_client.git/pkg/broker"
)

type HttpServer struct {
  port string
  broker *broker.Broker
  upgrader websocket.Upgrader
}

func NewServer(broker *broker.Broker) (*HttpServer) {
  return &HttpServer {
    port: ":8080",
    broker: broker,
    upgrader: websocket.Upgrader{CheckOrigin: checkOrigin(allowedOrigins())},
  }
}

// allowedOrigins reads ALLOWED_ORIGINS (comma separated). The default is the
// broker's own origin so a plain local setup keeps working.
func allowedOrigins() map[string]bool {
  raw := os.Getenv("ALLOWED_ORIGINS")
  if raw == "" {
    raw = "http://localhost:8080"
  }

  origins := map[string]bool{}
  for _, origin := range strings.Split(raw, ",") {
    origins[strings.TrimSpace(origin)] = true
  }

  return origins
}

// checkOrigin lets requests without an Origin header through: browsers always
// send it, so its absence means a non-browser client (websocat, services),
// which is not the cross-site scenario this guards against.
func checkOrigin(allowed map[string]bool) func(r *http.Request) bool {
  return func(r *http.Request) bool {
    origin := r.Header.Get("Origin")

    return origin == "" || allowed[origin]
  }
}

func (s *HttpServer) StartServer() {
  r := gin.Default()

  r.POST("/send", s.handleSendMessage)
  r.GET("/topics/:topicName", s.handleWebSocket)
  r.GET("/topics", s.topics)
  r.Run()
}

func (s *HttpServer) handleSendMessage(c *gin.Context) {
  var message sendMessageRequest

  c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)

  if err := c.ShouldBindJSON(&message); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"message": "Bad request", "ok": false,})

    return
  }

  if err := validateMessage(message); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "ok": false,})

    return
  }

  err, msg := s.broker.Publish(message.Name, message.Content)
  
  c.JSON(http.StatusOK, gin.H{
    "message": msg,
    "ok": !err,
  })
}

func (s *HttpServer) topics(c *gin.Context) {
  c.JSON(http.StatusOK, gin.H{
      "message": "Registered topics", 
      "ok": true, 
      "data": gin.H{
        "topics": s.broker.Topics(),
      },
    },
  )
}

func (s *HttpServer) handleWebSocket(c *gin.Context) {
  conn, err := s.upgrader.Upgrade(c.Writer, c.Request, nil)

  // Upgrade has already replied (403 on a rejected origin), so writing a
  // second response here would be dropped.
  if err != nil {
   return
  }
  
  defer conn.Close()
  
  topicName := c.Param("topicName")

  exists, queue := s.broker.Get(topicName)
  
  if !exists {
    errorMessage := "Queue does not exist"
    err := conn.WriteMessage(websocket.TextMessage, []byte(errorMessage))
    
    if err != nil {
      fmt.Println("Error while sending message:", err)
    }
    conn.Close()

    return
  }
  for {
   conn.WriteJSON(queue.GetAll())
   time.Sleep(time.Second)
  }

}
