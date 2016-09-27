package som

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"infra/monitoring/messages"
	sompubsub "infra/monitoring/pubsub"

	"golang.org/x/net/context"

	"cloud.google.com/go/pubsub"
)

var (
	projID     = "luci-milo"
	subName    = "som-dev"
	numConsume = 1000
)

// This is what we pull off the pubsub topic.
type buildMasterMsg struct {
	Master *messages.BuildExtract `json:"master"`
	Builds []*messages.Build      `json:"builds"`
}

func init() {
	go listen()
}

func listen() {
	log.Printf("making quit chanel")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	log.Printf("getting ctx bkg")
	ctx := context.Background()

	log.Printf("creating new pubsub client")
	client, err := pubsub.NewClient(ctx, projID)
	if err != nil {
		log.Fatalf("creating pubsub client: %v", err)
	}

	log.Printf("getting sub")
	sub := client.Subscription(subName)

	log.Printf("calling Pull")
	it, err := sub.Pull(ctx, pubsub.MaxExtension(time.Minute))
	if err != nil {
		fmt.Printf("error constructing iterator: %v", err)
		return
	}
	defer it.Stop()

	go func() {
		log.Printf("waiting to quit")
		<-quit
		log.Printf("stopping")
		it.Stop()
	}()

	go func() {
		log.Printf("about to consume %d messages", numConsume)
		for i := 0; i < numConsume; i++ {
			m, err := it.Next()
			if err == pubsub.Done {
				break
			}
			if err != nil {
				fmt.Printf("advancing iterator: %v\n", err)
				m.Done(false)
				break
			}

			reader, err := zlib.NewReader(bytes.NewReader(m.Data))
			if err != nil {
				fmt.Printf("zlib decoding: %v\n", err)
				m.Done(false)
				break
			}
			dec := json.NewDecoder(reader)
			extract := buildMasterMsg{}
			if err = dec.Decode(&extract); err != nil {
				fmt.Printf("json decoding: %v\n", err)
				m.Done(false)
				break
			}

			for _, b := range extract.Builds {
				err := sompubsub.HandleBuild(b)
				if err != nil {
					fmt.Printf("error: %+v\n", err)
				}
			}
			log.Printf("consumed a message")
			m.Done(true)
		}
	}()
}
