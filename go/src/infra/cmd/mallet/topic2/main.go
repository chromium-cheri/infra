package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"

	"cloud.google.com/go/pubsub"
)

func main() {
	// Replace with your project ID and topic/subscription names.
	projectID := "chromium-swarm-dev"
	if projectID == "" {
		fmt.Println("GOOGLE_CLOUD_PROJECT environment variable must be set.")
		os.Exit(1)
	}
	topicName := "my-topic"
	subscriptionName := "my-subscription"
	filter := "0"
	if len(os.Args) > 1 {
		filter = os.Args[1]
		subscriptionName = "my-subscription-" + filter
	}
	fmt.Printf("Created subscriber: %s\n", subscriptionName)

	ctx := context.Background()
	// Create a Pub/Sub client.
	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		log.Fatalf("pubsub.NewClient: %v", err)
	}
	defer client.Close()

	// Ensure the topic exists.
	topic := client.Topic(topicName)
	exists, err := topic.Exists(ctx)
	if err != nil {
		log.Fatalf("topic.Exists: %v", err)
		return
	} else if !exists {
		return
	}

	// Ensure the subscription exists.
	sub := client.Subscription(subscriptionName)
	exists, err = sub.Exists(ctx)
	if err != nil {
		log.Fatalf("sub.Exists: %v", err)
	}

	if !exists {
		sub, err = client.CreateSubscription(ctx, subscriptionName, pubsub.SubscriptionConfig{
			Topic:  topic,
			Filter: fmt.Sprintf("attributes.severity = %q", filter), // Example filter

		})
		if err != nil {
			log.Fatalf("CreateSubscription: %v", err)
		}
	}

	var wg sync.WaitGroup
	wg.Add(2)
	// m := map[string]bool{}
	go func() {
		defer wg.Done()
		sub := client.Subscription(subscriptionName)
		err := sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
			// if m[string(msg.Data)] {
			fmt.Printf("Got message: %q -> %s\n", string(msg.Data), msg.Attributes)
			msg.Ack()
			// } else {
			// 	fmt.Printf("Got message: %q -> %s !!!!!\n", string(msg.Data), msg.Attributes)
			// 	msg.Nack()
			// 	m[string(msg.Data)] = true
			// }
		})
		if err != nil {
			log.Fatalf("subscribe: %v", err)
		}
	}()
	wg.Wait()
	fmt.Println("Done.")
}
