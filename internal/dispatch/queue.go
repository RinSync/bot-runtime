package dispatch

import (
 "errors"
 "sync"
)

var ErrInvalidDelivery = errors.New("invalid delivery")

type Delivery struct {
 Key DeliveryKey
 Audience string
 Payload []byte
}

type Queue struct {
 mu sync.Mutex
 seen map[DeliveryKey]bool
 pending []Delivery
}

func NewQueue() *Queue { return &Queue{seen:make(map[DeliveryKey]bool)} }

// Enqueue accepts an already authenticated event intended for this runtime.
// It is an in-memory prototype; callers MUST NOT use it for durable ACKs.
func (q *Queue) Enqueue(d Delivery, expectedAudience string) (bool,error) {
 if d.Key.Origin=="" || d.Key.EventID=="" || expectedAudience=="" || d.Audience!=expectedAudience || len(d.Payload)==0 || len(d.Payload)>1024*1024 { return false,ErrInvalidDelivery }
 q.mu.Lock()
 defer q.mu.Unlock()
 if q.seen[d.Key] { return false,nil }
 d.Payload=append([]byte(nil),d.Payload...)
 q.seen[d.Key]=true
 q.pending=append(q.pending,d)
 return true,nil
}

// Pop transfers an event to a local worker; no retry or persistence yet.
func (q *Queue) Pop() (Delivery,bool) {
 q.mu.Lock()
 defer q.mu.Unlock()
 if len(q.pending)==0 { return Delivery{},false }
 d:=q.pending[0]
 q.pending[0]=Delivery{}
 q.pending=q.pending[1:]
 return d,true
}
