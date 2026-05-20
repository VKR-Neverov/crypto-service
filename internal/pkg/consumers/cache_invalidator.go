package consumers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/fidesy-pay/crypto-service/internal/pkg/model"
	"github.com/fidesy/sdk/common/logger"
	"go.uber.org/zap"
)

type (
	CacheInvalidator struct {
		cache Cache
	}

	Cache interface {
		Delete(ctx context.Context, key string) error
	}
)

func NewCacheInvalidator(
	cache Cache,
) *CacheInvalidator {
	return &CacheInvalidator{
		cache: cache,
	}
}

func (c *CacheInvalidator) Consume(ctx context.Context, msg []byte) error {
	logger.Info("New transaction message to delete...")
	transaction := new(model.Transaction)
	err := json.Unmarshal(msg, &transaction)
	if err != nil {
		return fmt.Errorf("json.Unmarshal: %v", err)
	}

	logger.Info("invalidate cache", zap.String("key", transaction.Chain+transaction.FromAddress))
	if err := c.cache.Delete(ctx, transaction.Chain+transaction.FromAddress); err != nil {
		return fmt.Errorf("cache.Delete: %w", err)
	}

	logger.Info("invalidate cache", zap.String("key", transaction.Chain+transaction.ToAddress))
	if err := c.cache.Delete(ctx, transaction.Chain+transaction.ToAddress); err != nil {
		return fmt.Errorf("cache.Delete: %w", err)
	}

	return nil
}
