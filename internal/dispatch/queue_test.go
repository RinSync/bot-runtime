package dispatch

import "testing"

func TestOriginScopedDeduplication(t *testing.T) {
 q:=NewQueue()
 audience:="https://bot.example"
 a:=Delivery{Key:DeliveryKey{"https://a.example","1"},Audience:audience,Payload:[]byte("a")}
 b:=Delivery{Key:DeliveryKey{"https://b.example","1"},Audience:audience,Payload:[]byte("b")}
 if ok,err:=q.Enqueue(a,audience);!ok||err!=nil {t.Fatal(ok,err)}
 a.Payload[0]='x'
 if ok,err:=q.Enqueue(a,audience);ok||err!=nil {t.Fatal("duplicate accepted",err)}
 if ok,err:=q.Enqueue(b,audience);!ok||err!=nil {t.Fatal(ok,err)}
 if _,err:=q.Enqueue(b,"https://other.example");err==nil {t.Fatal("wrong audience accepted")}
 first,ok:=q.Pop()
 if !ok||string(first.Payload)!="a" {t.Fatal(first,ok)}
 second,ok:=q.Pop()
 if !ok||second.Key!=b.Key {t.Fatal(second,ok)}
 if _,ok:=q.Pop();ok {t.Fatal("unexpected event")}
}
