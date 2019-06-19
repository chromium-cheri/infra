package cmd

import (
	"context"

	"cloud.google.com/go/pubsub"
)

// Receiver is a wrapper around pubsub.Subscription for testing purposes
type Receiver interface {
	Receive(context.Context, func(ctx context.Context, msg *pubsub.Message)) (err error)
}

// *pubsub.Subscription implements Receiver
var _ Receiver = &pubsub.Subscription{}
