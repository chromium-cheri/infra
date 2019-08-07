package pubsublib

import (
	"context"
	"sync"
	"testing"

	"cloud.google.com/go/pubsub"
)

type dummyReceiver struct {
	input []pubsub.Message
}

func (r *dummyReceiver) Receive(ctx context.Context, handler func(context.Context, *pubsub.Message)) error {
	wg := sync.WaitGroup{}
	c := make(chan pubsub.Message)

	go func() {
		for _, m := range r.input {
			c <- m
		}
		close(c)
	}()

	wg.Add(len(r.input))
	for m := range c {
		go func(msg pubsub.Message) {
			handler(ctx, &msg)
			wg.Done()
		}(m)
	}
	wg.Wait()
	<-ctx.Done()
	return nil
}

var _ Receiver = &dummyReceiver{}

func newReceiver(queue []pubsub.Message) Receiver {
	return &dummyReceiver{
		input: queue,
	}
}

func TestReadOneMessage(t *testing.T) {
	in := []pubsub.Message{{}}
	s := newReceiver(in)
	ctx, can := context.WithCancel(context.Background())
	ch := readToChannel(ctx, s)
	defer can()
	for moe := range ch {
		if moe.Error != nil {
			t.Fatalf("Error while reading messages to channel: %v\n", moe.Error)
		}
		if moe.Message != nil {
			break
		}
		t.Fatalf("Non-message, non-error found on channel. %v\n", moe)
	}
}
