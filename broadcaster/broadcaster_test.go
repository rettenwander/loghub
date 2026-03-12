package broadcaster_test

import (
	"github.com/rettenwander/loghub/broadcaster"
	"testing"
	"time"
)

func TestBroadcaster_Broadcast(t *testing.T) {
	b := broadcaster.New[string]()

	sub := b.Subscribe()

	b.Publish("hello")

	select {
	case msg := <-sub:
		if msg != "hello" {
			t.Fatalf("expected hello, got %s", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("did not receive broadcast")
	}
}

func TestBroadcaster_MultipleSubscribers(t *testing.T) {
	b := broadcaster.New[int]()

	sub1 := b.Subscribe()
	sub2 := b.Subscribe()

	b.Publish(42)

	for i, sub := range []<-chan int{sub1, sub2} {
		select {
		case v := <-sub:
			if v != 42 {
				t.Fatalf("subscriber %d got wrong value %d", i, v)
			}
		case <-time.After(time.Second):
			t.Fatalf("subscriber %d did not receive value", i)
		}
	}
}

func TestBroadcaster_MultipleMessages(t *testing.T) {
	b := broadcaster.New[int]()

	sub := b.Subscribe()

	b.Publish(1)
	b.Publish(2)

	for _, expected := range []int{1, 2} {
		select {
		case v := <-sub:
			if v != expected {
				t.Fatalf("expected %d got %d", expected, v)
			}
		case <-time.After(time.Second):
			t.Fatal("missing message")
		}
	}
}

func TestBroadcaster_Unsubscribe(t *testing.T) {
	b := broadcaster.New[string]()

	sub := b.Subscribe()
	b.Unsubscribe(sub)

	b.Publish("test")

	select {
	case v, ok := <-sub:
		if ok {
			t.Fatalf("unexpected message: %v", v)
		}
	case <-time.After(100 * time.Millisecond):
	}
}

func TestBroadcaster_NoSubscribers(t *testing.T) {
	b := broadcaster.New[int]()
	b.Publish(1)
}
