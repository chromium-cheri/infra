package main

import (
	"context"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"lucifer/flagx"
	"os"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/logging/gologger"

	"./pubsubtest"
)

const (
	// Project name to use for this testing utility
	Project = "google.com:pubsubtesting"
)

func getApplication() *cli.Application {
	return &cli.Application{
		Name:  "ipc-pubsub",
		Title: "Swarming tool for inter-process communication via pubsub",
		Context: func(ctx context.Context) context.Context {
			return gologger.StdConfig.Use(ctx)
		},
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			cmdPublish,
			cmdSubscribe,
		},
	}
}

var cmdPublish = &subcommands.Command{
	UsageLine: "publish -topic <topic> -project <project> -creds <path/to/creds> <options>",
	ShortDesc: "publish a message to a topic",
	CommandRun: func() subcommands.CommandRun {
		c := &publishRun{}
		c.registerCommonFlags(&c.Flags)
		c.Flags.StringVar(&c.messageFile, "file", "", "path to file to send as message")
		c.Flags.StringVar(&c.messageString, "message", "", "text string to send as message")
		c.Flags.Var(flagx.JSONMap(&c.attributes), "attributes", "map of attributes to add to the message")
		return c
	},
}

var cmdSubscribe = &subcommands.Command{
	UsageLine: "subscribe  -topic <topic> -project <project> -creds <path/to/creds> <options>",
	ShortDesc: "subscribe to a filtered topic",
	CommandRun: func() subcommands.CommandRun {
		c := &subscribeRun{}
		c.registerCommonFlags(&c.Flags)
		c.Flags.Var(flagx.JSONMap(&c.attributes), "attributes", "map of attributes to filter for")
		c.Flags.IntVar(&c.messageCount, "count", 1, "number of messages to read before returning")
		c.Flags.StringVar(&c.outputDir, "output", "", "path to directory to store output")
		c.Flags.StringVar(&c.subName, "sub_name", "", "name of subscription")
		c.Flags.DurationVar(&c.timeout, "timeout", time.Hour, "timeout to stop waiting for messages")
		return c
	},
}

type baseCmd struct {
	subcommands.CommandRunBase
	topic     string
	project   string
	credsFile string
}

func (c *baseCmd) registerCommonFlags(fs *flag.FlagSet) {
	fs.StringVar(&c.topic, "topic", "", "Pubsub topic to use")
	fs.StringVar(&c.project, "project", "", "Pubsub project to use")
	fs.StringVar(&c.credsFile, "creds", "", "Path to file for credentials")
}

type publishRun struct {
	baseCmd
	messageString string
	messageFile   string
	attributes    map[string]string
}

func (c *publishRun) Run(a subcommands.Application, args []string, env subcommands.Env) (rtCode int) {
	if c.messageFile != "" && c.messageString != "" {
		fmt.Fprintf(os.Stderr, "%s: Message string and message file are incompatible.\n", a.GetName())
		rtCode = 1
	}
	var message []byte
	if c.messageFile != "" {
		message, err := ioutil.ReadFile(c.messageFile)
		if err != nil {
			rtCode = 1
			_ = message
			fmt.Fprintf(os.Stderr, "%s: Message file %s could not be read.\n", a.GetName(), c.messageFile)
			return
		}
	} else {
		message = []byte(c.messageString)
	}
	err := c.main(a, message)
	if err != nil {
		rtCode = 1
		fmt.Fprintf(os.Stderr, "%s: Error sending message.\n", a.GetName())
	}
	return
}

func (c *publishRun) main(a subcommands.Application, message []byte) (err error) {
	ctx := context.Background()
	client, err := pubsubtest.SetUpClient(ctx, c.project)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	topic := pubsubtest.CreateTopicIfNotExists(client, c.topic)
	if err := pubsubtest.Publish(ctx, client, topic, message, c.attributes); err != nil {
		log.Fatalf("Failed to publish: %v", err)
	}
	return
}

type subscribeRun struct {
	baseCmd
	attributes   map[string]string
	messageCount int
	subName      string
	timeout      time.Duration
	outputDir    string
}

func (c *subscribeRun) Run(a subcommands.Application, args []string, env subcommands.Env) (rtCode int) {
	if c.outputDir == "" {
		log.Fatal("Output file is required.")
		return 1
	}
	fi, err := os.Stat(c.outputDir)
	if err != nil || !fi.IsDir() {
		log.Fatalf("Output file %s is not a directory", c.outputDir)
		return 1
	}
	if c.messageCount < 1 {
		log.Fatal("Subscriber waiting for no messages, aborting")
		return 1
	}
	minTimeout := 10 * time.Second
	if c.timeout < minTimeout {
		fmt.Print("Wait time too low, resetting to 10s")
		c.timeout = minTimeout
	}
	if c.subName == "" {
		timestamp, _ := time.Now().MarshalText()
		c.subName = "subscription-" + string(timestamp)
	}
	messages, err := c.main(a)
	if err != nil {
		rtCode = 1
	}
	for idx, msg := range messages {
		fileName := fmt.Sprintf("%s/%d", c.outputDir, idx)
		err = ioutil.WriteFile(fileName, msg, 0664)
		if err != nil {
			log.Fatalf("File %si is not writable", fileName)
			return 1
		}
	}
	return
}

func (c *subscribeRun) main(a subcommands.Application) (messages [][]byte, err error) {
	ctx := context.Background()
	client, err := pubsubtest.SetUpClient(ctx, c.project)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	topic := pubsubtest.CreateTopicIfNotExists(client, c.topic)
	conf := &pubsub.SubscriptionConfig{
		Topic: topic,
	}
	messages, err = pubsubtest.Subscribe(ctx, client, topic, c.subName, conf, c.attributes, c.messageCount)
	if err != nil {
		log.Printf("Error receiving messages: %s", err)
	}
	return
}
