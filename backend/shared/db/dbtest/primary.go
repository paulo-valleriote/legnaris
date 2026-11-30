package dbtest

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const primaryWaitTimeout = 60 * time.Second

const primaryPollInterval = 250 * time.Millisecond

type primaryProbe func(context.Context) (bool, error)

func waitForPrimary(ctx context.Context, probe primaryProbe, timeout, interval time.Duration) error {
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var lastErr error
	for {
		writable, err := probe(waitCtx)
		if err == nil && writable {
			return nil
		}
		if err != nil {
			lastErr = err
		}

		select {
		case <-waitCtx.Done():
			if lastErr != nil {
				return fmt.Errorf("wait for a writable mongo primary: %w", lastErr)
			}
			return fmt.Errorf("wait for a writable mongo primary: %w", waitCtx.Err())
		case <-time.After(interval):
		}
	}
}

func mongoPrimaryProbe(client *mongo.Client) primaryProbe {
	return func(ctx context.Context) (bool, error) {
		var hello bson.M
		if err := client.Database("admin").
			RunCommand(ctx, bson.D{{Key: "hello", Value: 1}}).
			Decode(&hello); err != nil {
			return false, err
		}
		if writable, ok := hello["isWritablePrimary"].(bool); ok {
			return writable, nil
		}
		if master, ok := hello["ismaster"].(bool); ok {
			return master, nil
		}
		return false, nil
	}
}
