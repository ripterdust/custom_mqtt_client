package queue

import (
  "encoding/json"
  "sync"
  "testing"
)

func TestConcurrentEnqueueDequeAndGetAllDoNotRace(t *testing.T) {
  q := &Queue{}
  var wg sync.WaitGroup

  for i := 0; i < 200; i++ {
    wg.Add(3)
    go func() { defer wg.Done(); q.Enqueue(q.CreateMessage("x")) }()
    go func() { defer wg.Done(); q.Deque() }()
    go func() { defer wg.Done(); q.GetAll() }()
  }
  wg.Wait()
}

func TestGetAllReturnsACopy(t *testing.T) {
  q := &Queue{}
  q.Enqueue(q.CreateMessage("a"))

  snapshot := q.GetAll()
  q.Deque()

  if len(snapshot) != 1 {
    t.Fatalf("snapshot changed after Deque: %v", snapshot)
  }
}

func TestGetAllOnEmptyQueueSerializesAsEmptyArray(t *testing.T) {
  q := &Queue{}
  q.Enqueue(q.CreateMessage("a"))
  q.Deque()

  out, _ := json.Marshal(q.GetAll())
  if string(out) != "[]" {
    t.Fatalf("expected [], got %s", out)
  }
}
