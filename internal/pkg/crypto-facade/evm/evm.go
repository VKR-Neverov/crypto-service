package evm

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	cachemethods "github.com/fidesy-pay/crypto-service/internal/pkg/crypto-facade/evm/cache-methods"
	evmdto "github.com/fidesy-pay/crypto-service/internal/pkg/crypto-facade/evm/dto"
	"github.com/fidesy-pay/crypto-service/internal/pkg/model"
	"github.com/fidesy/sdk/common/logger"
	"go.uber.org/zap"
)

const (
	balancesTopic          = "balances-json"
	defaultGasLimit uint64 = 21000
)

type (
	Service struct {
		client *ethclient.Client

		kafkaProducer KafkaProducer
		cache         Cache

		cacheMethods *cachemethods.Service

		chain     string
		mu        sync.RWMutex
		addresses map[string]*model.Wallet
	}

	KafkaProducer interface {
		ProduceMessage(topic string, messageBytes []byte)
	}

	BalanceChecker interface {
		GetBalance(ctx context.Context, publicKey string, withoutCache bool) (int64, error)
	}

	Cache interface {
		Get(ctx context.Context, key string, dst interface{}) (bool, error)
		Set(ctx context.Context, key string, val interface{}, expiration time.Duration) error
	}
)

func New(
	ctx context.Context,
	rpcURL string,
	chain string,
	cache Cache,
	kafkaProducer KafkaProducer,
) *Service {
	if kafkaProducer == nil {
		panic("kafka producer is required")
	}

	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		panic(fmt.Errorf("ethclient.Dial: %v", err))
	}

	cacheMethods := cachemethods.New(chain, client, cache)

	service := &Service{
		client:        client,
		kafkaProducer: kafkaProducer,
		cacheMethods:  cacheMethods,
		chain:         chain,
		addresses:     make(map[string]*model.Wallet),
	}

	go service.checkBalancesWorker(ctx)

	return service
}

func (s *Service) AddAddress(address string) {
	hashAddress := common.HexToHash(address)

	s.mu.Lock()
	s.addresses[hashAddress.String()] = &model.Wallet{PublicKey: address, Chain: s.chain}
	s.mu.Unlock()
}

func (s *Service) DeleteAddress(address string) error {
	hashAddress := common.HexToHash(address)

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.addresses[hashAddress.String()]; !ok {
		return errors.New("address not found")
	}
	delete(s.addresses, hashAddress.String())

	return nil
}

func (s *Service) Wallets() []*model.Wallet {
	s.mu.RLock()
	wallets := make([]*model.Wallet, 0, len(s.addresses))
	for _, wallet := range s.addresses {
		wallets = append(wallets, wallet)
	}
	s.mu.RUnlock()

	return wallets
}

func (s *Service) SendMessage(_ context.Context, wallet *model.Wallet, token string) {
	message := map[string]interface{}{
		"address": wallet.PublicKey,
		"balance": wallet.Balance,
		"chain":   wallet.Chain,
		"token":   token,
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		logger.Errorf("json.Marshal: %v", err)
		return
	}

	// send message to kafka
	s.kafkaProducer.ProduceMessage(balancesTopic, messageBytes)
}

func (s *Service) GenerateWallet() (string, string) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		log.Fatal(err)
	}

	privateKeyBytes := crypto.FromECDSA(privateKey)

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Println("error casting public key to ECDSA")
	}

	publicKeyHex := crypto.PubkeyToAddress(*publicKeyECDSA).Hex()

	return publicKeyHex, hexutil.Encode(privateKeyBytes)[2:]
}

func (s *Service) GetBalance(ctx context.Context, publicKey string, withoutCache bool) (int64, error) {
	return s.cacheMethods.GetBalance(ctx, publicKey, withoutCache)
}

func (s *Service) Transfer(ctx context.Context, params evmdto.TransferParams) (string, error) {
	privateKey, err := crypto.HexToECDSA(strings.TrimPrefix(params.SenderPrivateKey, "0x"))
	if err != nil {
		return "", fmt.Errorf("crypto.HexToECDSA: %w", err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return "", errors.New("error casting public key to ECDSA")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := s.client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return "", fmt.Errorf("client.PendingNonceAt: %w", err)
	}

	if params.GasLimit == 0 {
		params.GasLimit = defaultGasLimit
	}

	toAddress := common.HexToAddress(params.ReceiverPublicKey)
	_amount := big.NewInt(params.Amount)

	if params.GasPrice == 0 {
		params.GasPrice, err = s.SuggestGasPrice(ctx)
		if err != nil {
			return "", fmt.Errorf("SuggestGasPrice: %w", err)
		}
	}

	gasPrice := new(big.Int).SetUint64(params.GasPrice)

	var data []byte

	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       &toAddress,
		Value:    _amount,
		Gas:      params.GasLimit,
		GasPrice: gasPrice,
		Data:     data,
	})

	chainID, err := s.client.NetworkID(ctx)
	if err != nil {
		return "", fmt.Errorf("client.NetworkID: %w", err)
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return "", fmt.Errorf("types.SignTx: %w", err)
	}

	err = s.client.SendTransaction(ctx, signedTx)
	if err != nil {
		return "", fmt.Errorf("client.SendTransaction: %w", err)
	}

	return signedTx.Hash().String(), nil
}

func (s *Service) SuggestGasPrice(ctx context.Context) (uint64, error) {
	return s.cacheMethods.SuggestGasPrice(ctx)
}

func (s *Service) checkBalancesWorker(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			go s.checkBalances(ctx)
		}
	}
}

func (s *Service) checkBalances(ctx context.Context) {
	wallets := s.Wallets()

	for _, wallet := range wallets {
		balance, err := s.cacheMethods.GetBalance(ctx, wallet.PublicKey, true)
		if err != nil {
			logger.Errorf("GetBalance: %w", err)
			continue
		}

		if wallet.Balance == float64(balance) {
			continue
		}

		wallet.Balance = float64(balance)

		logger.Info(
			"produce message",
			zap.String("wallet", wallet.Chain),
			zap.Float64("balance", wallet.Balance),
			zap.String("token", ChainTokens[s.chain]),
		)
		s.SendMessage(ctx, wallet, ChainTokens[s.chain])
	}
}
