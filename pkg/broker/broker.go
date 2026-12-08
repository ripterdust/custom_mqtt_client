package broker

import (
	"sync"
  "math/rand"
  "time"

	"github.com/ripterdust/custom_mqtt_client.git/pkg/queue"
)

type Broker struct {
  queues map[string]*queue.Queue
  lock sync.RWMutex
}

func NewBroker() *Broker {
  return &Broker{
    queues: make(map[string]*queue.Queue),
  }
}

func (b *Broker) ProcessQueue(name string) {
  b.lock.RLock()
  queue := b.queues[name]
  b.lock.RUnlock()

  for {

    if queue.IsEmpty() {
      timer := rand.Intn(10)
      
      time.Sleep(time.Duration(timer) * time.Second)
      
      continue
    }
    timer := rand.Intn(10)
    time.Sleep(time.Duration(timer) * time.Second)
  
    queue.Deque()
  }
}


// getOrCreateQueue keeps the existence check and the insert under one lock,
// otherwise two requests for the same new topic would both create it.
func (b *Broker) getOrCreateQueue(name string) *queue.Queue {
  b.lock.Lock()
  defer b.lock.Unlock()

  if q, exists := b.queues[name]; exists {
    return q
  }

  q := &queue.Queue{}
  b.queues[name] = q
  go b.ProcessQueue(name)

  return q
}


func (b *Broker) Publish(queueName string, msg string) (bool, string) {
  queue := b.getOrCreateQueue(queueName)
  message := queue.CreateMessage(msg)
  queue.Enqueue(message)

  return false, "Message published successfully"
}

func (b *Broker) Get(queueName string) (bool, *queue.Queue) {
  b.lock.RLock()
  defer b.lock.RUnlock()

  q, exists := b.queues[queueName]

  if !exists {
        return false, &queue.Queue{}
  }  
  
  return true, q
}

func (b *Broker) Topics() []string {
  b.lock.RLock()
  defer b.lock.RUnlock()

  keys := []string{}

  for key := range b.queues {
    keys = append(keys, key)
  }

  return keys
}
