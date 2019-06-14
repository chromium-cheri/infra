package cmd

import (
	"context"

	"cloud.google.com/go/pubsub"
)

type Receiver interface {
	Receive(context.Context, func(ctx context.Context, msg *pubsub.Message)) (err error)
}

// Pubsub subscriptions implement SubscriptionInterface
var _ Receiver = &pubsub.Subscription{}
