package queue

import (
  "sync"

  "github.com/google/uuid"
)

type Message struct {
  Id          string
  Content     string
}

type Queue struct {
  mu       sync.Mutex
  messages []Message
}

func (q *Queue) Enqueue(message Message){
  q.mu.Lock()
  defer q.mu.Unlock()

  q.messages = append(q.messages, message)
}


// GetAll returns a non-nil copy: callers serialize it while publishers keep
// appending, and a nil slice would be sent to websocket clients as null.
func (q *Queue) GetAll() []Message {
  q.mu.Lock()
  defer q.mu.Unlock()

  snapshot := make([]Message, len(q.messages))
  copy(snapshot, q.messages)

  return snapshot
}

func (q *Queue) Deque() Message {
  q.mu.Lock()
  defer q.mu.Unlock()

  if len(q.messages) == 0 {
    return Message{}
  }
  
  message := q.messages[0]
  q.messages = q.messages[1:]

  return message
}

func generageId() string {
  return uuid.New().String()
}

func (q *Queue) CreateMessage(content string) Message {
  return Message {
    Content: content,
    Id: generageId(),
  }
}

func (q *Queue) IsEmpty() bool {
  q.mu.Lock()
  defer q.mu.Unlock()

  return len(q.messages) == 0
}

func (q *Queue) Front() Message {
  q.mu.Lock()
  defer q.mu.Unlock()

  return q.messages[0]
}
