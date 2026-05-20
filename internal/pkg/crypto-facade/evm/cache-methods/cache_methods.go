package cachemethods

import (
	"context"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/opentracing/opentracing-go"
)

type (
	Service struct {
		mu        sync.RWMutex
		lockByKey map[string]*sync.RWMutex

		chain     string
		ethClient EthClient
		cache     Cache
	}

	EthClient interface {
		BalanceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (*big.Int, error)
		SuggestGasPrice(ctx context.Context) (*big.Int, error)
	}

	Cache interface {
		Get(ctx context.Context, key string, dst interface{}) (bool, error)
		Set(ctx context.Context, key string, val interface{}, expiration time.Duration) error
	}
)

func New(
	chain string,
	ethClient EthClient,
	cache Cache,
) *Service {
	return &Service{
		lockByKey: make(map[string]*sync.RWMutex),

		chain:     chain,
		ethClient: ethClient,
		cache:     cache,
	}
}

func (s *Service) SuggestGasPrice(ctx context.Context) (uint64, error) {
	key := fmt.Sprintf("gasPrice_%s", s.chain)

	var gasPrice uint64
	found, err := s.cache.Get(ctx, key, &gasPrice)
	if err != nil {
		return 0, fmt.Errorf("cache.Get: %w", err)
	}

	if found {
		return gasPrice, nil
	}

	gasPrice, err = s.suggestGasPrice(ctx)
	if err != nil {
		return 0, err
	}

	err = s.cache.Set(ctx, key, gasPrice, 15*time.Second)
	if err != nil {
		return 0, fmt.Errorf("cache.Set: %w", err)
	}

	return gasPrice, nil

}

func (s *Service) GetBalance(ctx context.Context, publicKey string, withoutCache bool) (int64, error) {
	key := s.chain + publicKey

	s.mu.RLock()
	lock, exists := s.lockByKey[key]
	s.mu.RUnlock()

	if !exists {
		s.mu.Lock()
		lock = &sync.RWMutex{}
		s.lockByKey[key] = lock
		s.mu.Unlock()
	}

	if !withoutCache {
		lock.RLock()

		var balance int64
		found, err := s.cache.Get(ctx, key, &balance)
		if err != nil {
			lock.RUnlock()
			return 0, fmt.Errorf("cache.Get: %w", err)
		}

		lock.RUnlock()

		if found {
			return balance, nil
		}
	}

	lock.Lock()

	balance, err := s.getBalance(ctx, publicKey)
	if err != nil {
		lock.Unlock()
		return 0, err
	}

	err = s.cache.Set(ctx, key, balance, 10*time.Second)
	if err != nil {
		lock.Unlock()
		return 0, fmt.Errorf("cache.Set: %w", err)
	}

	lock.Unlock()

	return balance, nil
}

func (s *Service) suggestGasPrice(ctx context.Context) (uint64, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SuggestGasPrice")
	defer span.Finish()

	gasPrice, err := s.ethClient.SuggestGasPrice(ctx)
	if err != nil {
		return 0, fmt.Errorf("client.SuggestGasPrice: %w", err)
	}

	return gasPrice.Uint64(), nil
}

func (s *Service) getBalance(ctx context.Context, publicKey string) (int64, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "GetBalance")
	defer span.Finish()

	address := common.HexToAddress(publicKey)
	balance, err := s.ethClient.BalanceAt(ctx, address, nil)
	if err != nil {
		return 0, fmt.Errorf("ethClient.BalanceAt: %w", err)
	}

	return balance.Int64(), nil
}
