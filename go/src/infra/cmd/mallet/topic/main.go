package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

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
	}
	if !exists {
		topic, err = client.CreateTopic(ctx, topicName)
		if err != nil {
			log.Fatalf("CreateTopic: %v", err)
		}
	}

	// Ensure the subscription exists.
	sub := client.Subscription(subscriptionName)
	exists, err = sub.Exists(ctx)
	if err != nil {
		log.Fatalf("sub.Exists: %v", err)
	}

	if !exists {
		sub, err = client.CreateSubscription(ctx, subscriptionName, pubsub.SubscriptionConfig{
			Topic: topic,
		})
		if err != nil {
			log.Fatalf("CreateSubscription: %v", err)
		}
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		if err := publish(ctx, client, topicName, 20); err != nil {
			log.Fatalf("publish: %v", err)
		}
	}()
	wg.Wait()
	fmt.Println("Done.")
}

func publish(ctx context.Context, client *pubsub.Client, topicName string, numMessages int) error {
	topic := client.Topic(topicName)
	t := time.Now().String()
	for i := 0; i < numMessages; i++ {
		msg := fmt.Sprintf("Msg%s-=-%d", t, i)
		result := topic.Publish(ctx, &pubsub.Message{
			Data: []byte(msg),
			Attributes: map[string]string{
				"severity": fmt.Sprintf("%d", (i%3)+1),
			},
		})
		id, err := result.Get(ctx)
		if err != nil {
			return fmt.Errorf("publish: %w", err)
		}
		fmt.Printf("Published message %q: %s\n", msg, id)
	}
	return nil
}

func subscribe(ctx context.Context, client *pubsub.Client, subName string) error {
	sub := client.Subscription(subName)
	err := sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		fmt.Printf("Got message: %q\n", string(msg.Data))
		msg.Ack()
	})
	if err != nil {
		return fmt.Errorf("receive: %w", err)
	}
	return nil
}
