package broker

import (
  "fmt"
  "sync"
  "testing"
)

func TestPublishConcurrentNewTopicsDoesNotRace(t *testing.T) {
  b := NewBroker()
  var wg sync.WaitGroup

  for i := 0; i < 500; i++ {
    wg.Add(1)
    go func(i int) {
      defer wg.Done()
      b.Publish(fmt.Sprintf("topic-%d", i), "x")
    }(i)
  }
  wg.Wait()

  if got := len(b.Topics()); got != 500 {
    t.Fatalf("expected 500 topics, got %d", got)
  }
}

func TestPublishConcurrentSameTopicKeepsEveryMessage(t *testing.T) {
  b := NewBroker()
  var wg sync.WaitGroup

  for i := 0; i < 200; i++ {
    wg.Add(1)
    go func() {
      defer wg.Done()
      b.Publish("shared", "x")
    }()
  }
  wg.Wait()

  _, q := b.Get("shared")
  if got := len(q.GetAll()); got != 200 {
    t.Fatalf("expected 200 messages, got %d", got)
  }
}
