package pubsub

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"cloud.google.com/go/pubsub"
)

type Client struct {
	client    *pubsub.Client
	projectID string
}

type Message struct {
	Topic string      `json:"topic"`
	Data  interface{} `json:"data"`
}

func NewClient(ctx context.Context) (*Client, error) {
	projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")
	if projectID == "" {
		projectID = "auction-local"
	}

	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return &Client{
		client:    client,
		projectID: projectID,
	}, nil
}

func (c *Client) CreateTopicIfNotExists(ctx context.Context, topicID string) error {
	topic := c.client.Topic(topicID)
	exists, err := topic.Exists(ctx)
	if err != nil {
		return err
	}

	if !exists {
		_, err = c.client.CreateTopic(ctx, topicID)
		if err != nil {
			return err
		}
		log.Printf("Created topic: %s", topicID)
	}

	return nil
}

func (c *Client) CreateSubscriptionIfNotExists(ctx context.Context, subscriptionID, topicID string) error {
	sub := c.client.Subscription(subscriptionID)
	exists, err := sub.Exists(ctx)
	if err != nil {
		return err
	}

	if !exists {
		topic := c.client.Topic(topicID)
		_, err = c.client.CreateSubscription(ctx, subscriptionID, pubsub.SubscriptionConfig{
			Topic: topic,
		})
		if err != nil {
			return err
		}
		log.Printf("Created subscription: %s for topic: %s", subscriptionID, topicID)
	}

	return nil
}

func (c *Client) Publish(ctx context.Context, topicID string, data interface{}) error {
	topic := c.client.Topic(topicID)
	
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	result := topic.Publish(ctx, &pubsub.Message{
		Data: jsonData,
	})

	_, err = result.Get(ctx)
	return err
}

func (c *Client) Subscribe(ctx context.Context, subscriptionID string, handler func(context.Context, []byte) error) error {
	sub := c.client.Subscription(subscriptionID)
	
	return sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		if err := handler(ctx, msg.Data); err != nil {
			log.Printf("Error handling message: %v", err)
			msg.Nack()
			return
		}
		msg.Ack()
	})
}

func (c *Client) Close() error {
	return c.client.Close()
}