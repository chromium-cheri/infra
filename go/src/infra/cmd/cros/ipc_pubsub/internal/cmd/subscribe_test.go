package cmd

import (
	"bytes"
	"context"
	"testing"

	"cloud.google.com/go/pubsub"
)

type MockSubscription []pubsub.Message

func (s *MockSubscription) Receive(ctx context.Context, f func(context.Context, *pubsub.Message)) error {
	for _, msg := range *s {
		f(ctx, &msg)
	}
	return nil
}

// *MockSubscription implements Receiver
var _ Receiver = &MockSubscription{}

func TestReceiveOneMessage(t *testing.T) {
	expected_string := "Hello, World"
	expected_bytes := []byte(expected_string)
	msg := pubsub.Message{
		ID:   "1",
		Data: expected_bytes,
	}
	sub := &MockSubscription{msg}
	ctx := context.Background()
	bs, err := Subscribe(ctx, sub, map[string]string{}, 1)
	if err != nil {
		t.Errorf("Error receiving a message: %s", err)
	}
	if len(bs) != 1 {
		t.Errorf("Expected one byte array, got %v: %v", len(bs), bs)
	}
	if !bytes.Equal(bs[0], expected_bytes) {
		t.Errorf("Unexpected message string.\nWanted: %v\n   Got:%v", expected_string, string(bs[0]))
	}
}

func TestReceiveMultipleMessages(t *testing.T) {
	expected_strings := []string{"Hello, World", "foobar"}
	var msgs []pubsub.Message
	for i, s := range expected_strings {
		msgs[i] = pubsub.Message{
			ID:   string(i),
			Data: []byte(s),
		}
	}
	sub := MockSubscription(msgs)
	ctx := context.Background()
	bss, err := Subscribe(ctx, &sub, map[string]string{}, 2)
	if err != nil {
		t.Errorf("Error receiving a message: %s", err)
	}
	if len(bss) != 2 {
		t.Fatalf("Expected two byte arrays, got %v: %v", len(bss), bss)
	}
	for i, bs := range bss {
		if !bytes.Equal(bs, []byte(expected_strings[i])) {
			t.Errorf("Unexpected message string.\nWanted: %v\n   Got:%v", expected_strings[i], string(bs))
		}
	}
}

func TestReceiveSpecifiedNumberOfMessages(t *testing.T) {
	expected_strings := []string{"Hello, World", "foobar"}
	var msgs []pubsub.Message
	for i, s := range expected_strings {
		msgs[i] = pubsub.Message{
			ID:   string(i),
			Data: []byte(s),
		}
	}
	sub := MockSubscription(msgs)
	ctx := context.Background()
	bs, err := Subscribe(ctx, &sub, map[string]string{}, 1)
	if err != nil {
		t.Errorf("Error receiving a message: %s", err)
	}
	if len(bs) != 1 {
		t.Errorf("Expected one byte array, got %v: %v", len(bs), bs)
	}
	if !bytes.Equal(bs[0], []byte(expected_strings[0])) {
		t.Errorf("Unexpected message string.\nWanted: %v\n   Got:%v", expected_strings[0], string(bs[0]))
	}
}
