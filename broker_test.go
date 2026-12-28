package pubsub

import "testing"

func TestBrokerRemovesEmptyTopics(t *testing.T) {
	b := NewBroker()
	first, err := b.Attach()
	if err != nil {
		t.Fatal(err)
	}
	second, err := b.Attach()
	if err != nil {
		t.Fatal(err)
	}

	b.Subscribe(first, "shared", "private")
	b.Subscribe(second, "shared")
	b.Unsubscribe(first, "shared", "private")
	if topics := b.GetTopics(); len(topics) != 1 || topics[0] != "shared" {
		t.Errorf("after unsubscribe got %v, want only shared", topics)
	}

	b.Detach(second)
	if topics := b.GetTopics(); len(topics) != 0 {
		t.Errorf("after detach got %v, want no topics", topics)
	}

	b.Subscribe(first, "shared")
	if count := b.Subscribers("shared"); count != 1 {
		t.Errorf("after resubscribe got %d subscribers, want 1", count)
	}
}

func TestGetTopicsWhileUnsubscribing(t *testing.T) {
	b := NewBroker()
	s, err := b.Attach()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			b.Subscribe(s, "events")
			b.Unsubscribe(s, "events")
		}
	}()
	for i := 0; i < 100; i++ {
		b.GetTopics()
	}
	<-done
	if topics := b.GetTopics(); len(topics) != 0 {
		t.Errorf("got %v, want no topics", topics)
	}
}
