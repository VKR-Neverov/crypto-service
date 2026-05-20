package crypto_facade

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/fidesy-pay/crypto-service/internal/config"
	"github.com/fidesy-pay/crypto-service/internal/pkg/crypto-facade/evm"
	evmdto "github.com/fidesy-pay/crypto-service/internal/pkg/crypto-facade/evm/dto"
	"github.com/fidesy-pay/crypto-service/internal/pkg/dto"
	"github.com/fidesy-pay/crypto-service/internal/pkg/model"
	"github.com/fidesy-pay/crypto-service/internal/pkg/storage"
	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	"github.com/fidesy/sdk/common/logger"
	"github.com/fidesy/sdk/common/postgres"
	"github.com/samber/lo"
)

const defaultGasLimit uint64 = 50000

var chainClient = make(map[string]Blockchain)

type (
	Service struct {
		errChan       chan error
		storage       Storage
		cache         Cache
		kafkaProducer KafkaProducer
	}

	Blockchain interface {
		AddAddress(address string)
		DeleteAddress(address string) error
		GenerateWallet() (string, string)
		Transfer(ctx context.Context, params evmdto.TransferParams) (string, error)
		GetBalance(ctx context.Context, publicKey string, withoutCache bool) (int64, error)
		SuggestGasPrice(ctx context.Context) (uint64, error)
	}

	KafkaProducer interface {
		ProduceMessage(topic string, messageBytes []byte)
	}

	Storage interface {
		CreateWallet(ctx context.Context, wallet *model.Wallet) (*model.Wallet, error)
		CreateInvoiceWallet(ctx context.Context, invoiceID, walletID string) error
		CreateClientWallet(ctx context.Context, clientID, walletID string) error
		ListWallets(ctx context.Context, filter storage.ListWalletsFilter) ([]*model.Wallet, error)
		CreateTransaction(ctx context.Context, tx *model.Transaction) (*model.Transaction, error)
		ListTransactions(ctx context.Context, filter storage.ListTransactionsFilter, pagination postgres.Pagination) ([]*model.Transaction, error)
	}

	Cache interface {
		Get(ctx context.Context, key string, dst interface{}) (bool, error)
		Set(ctx context.Context, key string, val interface{}, expiration time.Duration) error
	}
)

func New(
	ctx context.Context,
	storage Storage,
	cache Cache,
	kafkaProducer KafkaProducer,
) (*Service, error) {
	service := &Service{
		storage: storage,
	}

	service.errChan = make(chan error)

	// Polygon service
	polygonRpcURL := config.Get(config.PolygonRpcURL).(string)
	polygonService := evm.New(ctx, polygonRpcURL, "polygon", cache, kafkaProducer)
	chainClient["polygon"] = polygonService

	// Arbitrum service
	arbitrumRpcURL := config.Get(config.ArbitrumRpcURL).(string)
	arbitrumService := evm.New(ctx, arbitrumRpcURL, "arbitrum", cache, kafkaProducer)
	chainClient["arbitrum"] = arbitrumService

	// Optimism service
	optimismRpcURL := config.Get(config.OptimismRpcURL).(string)
	optimismService := evm.New(ctx, optimismRpcURL, "optimism", cache, kafkaProducer)
	chainClient["optimism"] = optimismService

	return service, nil
}

func (s *Service) Err() error {
	return <-s.errChan
}

func (s *Service) AcceptCrypto(ctx context.Context, req *desc.AcceptCryptoRequest) (string, error) {
	blockchainClient, ok := chainClient[req.GetChain()]
	if !ok {
		return "", ErrChainClientNotFoundByChainName(req.GetChain())
	}

	// trying to get existing wallet
	wallets, err := s.storage.ListWallets(ctx, storage.ListWalletsFilter{
		InvoiceIDIn: []string{req.GetInvoiceId()},
		ChainIn:     []string{req.GetChain()},
	})
	if err != nil {
		return "", fmt.Errorf("storage.ListWallets: %w", err)
	}

	if len(wallets) > 0 {
		return wallets[0].PublicKey, nil
	}

	publicKey, privateKey := blockchainClient.GenerateWallet()

	// delete all others chains balance checks
	err = s.CancelAcceptingCrypto(ctx, dto.CancelAcceptingCryptoParams{
		InvoiceID: req.GetInvoiceId(),
	})
	if err != nil {
		return "", err
	}

	blockchainClient.AddAddress(publicKey)

	wallet, err := s.storage.CreateWallet(ctx, &model.Wallet{
		PublicKey:  publicKey,
		PrivateKey: privateKey,
		Chain:      req.GetChain(),
	})
	if err != nil {
		return "", fmt.Errorf("storage.CreateWallet: %w", err)
	}

	err = s.storage.CreateInvoiceWallet(ctx, req.GetInvoiceId(), wallet.ID.String())
	if err != nil {
		return "", fmt.Errorf("storage.CreateInvoiceWallet: %w", err)
	}

	return publicKey, nil
}

func (s *Service) CancelAcceptingCrypto(ctx context.Context, params dto.CancelAcceptingCryptoParams) error {
	wallets, err := s.storage.ListWallets(ctx, storage.ListWalletsFilter{
		InvoiceIDIn: []string{params.InvoiceID},
	})
	if err != nil {
		return fmt.Errorf("storage.ListWallets: %w", err)
	}

	if len(wallets) == 0 {
		return nil
	}

	for _, wallet := range wallets {
		blockchainClient, ok := chainClient[wallet.Chain]
		if !ok {
			logger.Errorf("%v", ErrChainClientNotFoundByChainName(wallet.Chain))
			continue
		}

		err = blockchainClient.DeleteAddress(wallet.PublicKey)
		if err != nil {
			logger.Errorf("blockchainClient.DeleteAddress: %w", err)
			continue
		}
	}

	return nil
}

func (s *Service) CreateWallet(ctx context.Context, clientID string) (*model.Wallet, error) {
	blockchainClient, ok := chainClient["polygon"]
	if !ok {
		return nil, ErrChainClientNotFoundByChainName("polygon")
	}

	publicKey, privateKey := blockchainClient.GenerateWallet()

	evmChains := []string{"polygon", "arbitrum", "optimism"}
	wallet := new(model.Wallet)

	for _, chain := range evmChains {
		wallet = &model.Wallet{
			PublicKey:  publicKey,
			PrivateKey: privateKey,
			Chain:      chain,
		}

		wallet, err := s.storage.CreateWallet(ctx, wallet)
		if err != nil {
			return nil, fmt.Errorf("storage.CreateWallet: %w", err)
		}

		err = s.storage.CreateClientWallet(ctx, clientID, wallet.ID.String())
		if err != nil {
			return nil, fmt.Errorf("storage.CreateClientWallet: %w", err)
		}
	}

	return wallet, nil
}

func (s *Service) ListWallets(ctx context.Context, reqFilter *desc.ListWalletsRequest_Filter) ([]*model.Wallet, error) {
	filter := storage.ListWalletsFilter{
		ClientIDIn: reqFilter.GetClientIdIn(),
		AddressIn:  reqFilter.GetAddressIn(),
	}

	wallets, err := s.storage.ListWallets(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("storage.ListWallets: %w", err)
	}

	return wallets, nil
}

func (s *Service) GetBalance(ctx context.Context, req *desc.GetBalanceRequest) (float64, error) {
	blockchainClient, ok := chainClient[req.GetChain()]
	if !ok {
		return 0, ErrChainClientNotFoundByChainName(req.GetChain())
	}

	balance, err := blockchainClient.GetBalance(ctx, req.GetAddress(), req.GetWithoutCache())
	if err != nil {
		return 0, fmt.Errorf("blockchainClient.GetBalance: %w", err)
	}

	return float64(balance) / 1e18, nil
}

func (s *Service) SuggestGasPrice(ctx context.Context, chain string) (uint64, error) {
	blockchainClient, ok := chainClient[chain]
	if !ok {
		return 0, ErrChainClientNotFoundByChainName(chain)
	}

	gasPrice, err := blockchainClient.SuggestGasPrice(ctx)
	if err != nil {
		return 0, fmt.Errorf("blockchainClient.SuggestGasPrice: %w", err)
	}

	return gasPrice, nil
}

func (s *Service) SuggestFee(ctx context.Context, params dto.SuggestFeeParams) (uint64, error) {
	if params.GasLimit == 0 {
		params.GasLimit = defaultGasLimit
	}

	gasPrice, err := s.SuggestGasPrice(ctx, params.Chain)
	if err != nil {
		return 0, fmt.Errorf("SuggestGasPrice: %w", err)
	}

	fee := new(big.Int).Mul(
		big.NewInt(int64(gasPrice)),
		big.NewInt(int64(params.GasLimit)),
	)

	return fee.Uint64(), nil
}

func (s *Service) Transfer(ctx context.Context, params dto.TransferParams) (string, error) {
	switch {
	case params.ReceiverAddress != "":
		return s.transferWithAddress(ctx, params)

	case params.ReceiverClientID != "":
		return s.transferWithReceiverClientID(ctx, params)

	case params.InvoiceID != "":
		return s.transferWithInvoice(ctx, params)

	default:
		return "", errors.New("missing required params")
	}
}

func (s *Service) transferWithAddress(ctx context.Context, params dto.TransferParams) (string, error) {
	if !common.IsHexAddress(params.ReceiverAddress) {
		return "", errors.New("address is not valid")
	}

	clientWallets, err := s.storage.ListWallets(ctx, storage.ListWalletsFilter{
		ClientIDIn: []string{params.ClientID},
		ChainIn:    []string{params.Chain},
	})
	if err != nil {
		return "", fmt.Errorf("storage.ListWallets: %w", err)
	}
	if len(clientWallets) == 0 {
		return "", fmt.Errorf("client wallet: %w", postgres.ErrNotFound)
	}

	clientWallet := clientWallets[0]

	blockchainClient, ok := chainClient[params.Chain]
	if !ok {
		return "", ErrChainClientNotFoundByChainName(params.Chain)
	}

	hash, err := blockchainClient.Transfer(ctx, evmdto.TransferParams{
		SenderPrivateKey:  clientWallet.PrivateKey,
		ReceiverPublicKey: params.ReceiverAddress,
		Amount:            int64(params.Amount * 1e18),
		GasPrice:          params.GasPrice,
		GasLimit:          params.GasLimit,
	})
	if err != nil {
		return "", fmt.Errorf("blockchainClient.Transfer: %w", err)
	}

	_, err = s.storage.CreateTransaction(ctx, &model.Transaction{
		FromAddress: clientWallet.PublicKey,
		ToAddress:   params.ReceiverAddress,
		Amount:      int64(params.Amount * 1e18),
		Chain:       params.Chain,
		Token:       evm.ChainTokens[params.Chain],
		Hash:        hash,
	})
	if err != nil {
		return "", fmt.Errorf("storage.CreateTransaction: %w", err)
	}

	return hash, nil
}

func (s *Service) transferWithReceiverClientID(ctx context.Context, params dto.TransferParams) (string, error) {
	clientWallets, err := s.storage.ListWallets(ctx, storage.ListWalletsFilter{
		ClientIDIn: []string{params.ClientID},
		ChainIn:    []string{params.Chain},
	})
	if err != nil {
		return "", fmt.Errorf("storage.ListWallets: %w", err)
	}
	if len(clientWallets) == 0 {
		return "", fmt.Errorf("client wallet: %w", postgres.ErrNotFound)
	}

	clientWallet := clientWallets[0]

	receiverWallets, err := s.storage.ListWallets(ctx, storage.ListWalletsFilter{
		ClientIDIn: []string{params.ReceiverClientID},
		ChainIn:    []string{params.Chain},
	})
	if err != nil {
		return "", fmt.Errorf("storage.ListWallets: %w", err)
	}
	if len(receiverWallets) == 0 {
		return "", fmt.Errorf("receiver client wallet: %w", postgres.ErrNotFound)
	}

	receiverWallet := receiverWallets[0]

	blockchainClient, ok := chainClient[params.Chain]
	if !ok {
		return "", ErrChainClientNotFoundByChainName(params.Chain)
	}

	hash, err := blockchainClient.Transfer(ctx, evmdto.TransferParams{
		SenderPrivateKey:  clientWallet.PrivateKey,
		ReceiverPublicKey: receiverWallet.PublicKey,
		Amount:            int64(params.Amount * 1e18),
		GasPrice:          params.GasPrice,
		GasLimit:          params.GasLimit,
	})
	if err != nil {
		return "", fmt.Errorf("blockchainClient.Transfer: %w", err)
	}

	_, err = s.storage.CreateTransaction(ctx, &model.Transaction{
		FromAddress: clientWallet.PublicKey,
		ToAddress:   receiverWallet.PublicKey,
		Amount:      int64(params.Amount * 1e18),
		Chain:       params.Chain,
		Token:       evm.ChainTokens[params.Chain],
		Hash:        hash,
	})
	if err != nil {
		return "", fmt.Errorf("storage.CreateTransaction: %w", err)
	}

	return hash, nil
}

func (s *Service) transferWithInvoice(ctx context.Context, params dto.TransferParams) (string, error) {
	wallets, err := s.storage.ListWallets(ctx, storage.ListWalletsFilter{
		InvoiceIDIn: []string{params.InvoiceID},
	})
	if err != nil {
		return "", fmt.Errorf("storage.ListWallets: %w", err)
	}
	if len(wallets) == 0 {
		return "", fmt.Errorf("invoice wallet: %w", postgres.ErrNotFound)
	}

	wallet := wallets[0]

	blockchainClient, ok := chainClient[wallet.Chain]
	if !ok {
		return "", ErrChainClientNotFoundByChainName(wallet.Chain)
	}

	clientWallets, err := s.storage.ListWallets(ctx, storage.ListWalletsFilter{
		ClientIDIn: []string{params.ClientID},
		ChainIn:    []string{wallet.Chain},
	})
	if err != nil {
		return "", fmt.Errorf("storage.ListWallets: %w", err)
	}
	if len(clientWallets) == 0 {
		return "", fmt.Errorf("client wallet: %w", postgres.ErrNotFound)
	}

	clientWallet := clientWallets[0]

	balance, err := blockchainClient.GetBalance(ctx, wallet.PublicKey, true)
	if err != nil {
		return "", fmt.Errorf("blockchainClient.GetBalance: %w", err)
	}

	transactionFee, err := s.SuggestFee(ctx, dto.SuggestFeeParams{
		Chain:    wallet.Chain,
		GasLimit: params.GasLimit,
	})
	if err != nil {
		return "", fmt.Errorf("SuggestFee: %w", err)
	}

	amount := balance - int64(transactionFee)

	hash, err := blockchainClient.Transfer(ctx, evmdto.TransferParams{
		SenderPrivateKey:  wallet.PrivateKey,
		ReceiverPublicKey: clientWallet.PublicKey,
		Amount:            amount,
		GasPrice:          params.GasPrice,
		GasLimit:          params.GasLimit,
	})
	if err != nil {
		return "", fmt.Errorf("blockchainClient.Transfer: %w", err)
	}

	_, err = s.storage.CreateTransaction(ctx, &model.Transaction{
		FromAddress: wallet.PublicKey,
		ToAddress:   clientWallet.PublicKey,
		Amount:      amount,
		Chain:       wallet.Chain,
		Token:       evm.ChainTokens[wallet.Chain],
		Hash:        hash,
	})
	if err != nil {
		return "", fmt.Errorf("storage.CreateTransaction: %w", err)
	}

	return hash, nil
}

func (s *Service) ListTransactions(ctx context.Context, params dto.ListTransactionsParams) ([]*model.Transaction, error) {
	addressIn := params.Filter.AddressIn

	if len(params.Filter.ClientIDIn) > 0 {
		wallets, err := s.storage.ListWallets(ctx, storage.ListWalletsFilter{
			ClientIDIn: params.Filter.ClientIDIn,
		})
		if err != nil {
			return nil, fmt.Errorf("storage.ListWallets: %w", err)
		}

		addresses := lo.Map(wallets, func(wallet *model.Wallet, _ int) string {
			return wallet.PublicKey
		})

		addressIn = append(addressIn, addresses...)
	}

	transactions, err := s.storage.ListTransactions(
		ctx,
		storage.ListTransactionsFilter{
			AddressIn: addressIn,
		},
		postgres.NewPagination(params.Page, params.PerPage),
	)
	if err != nil {
		return nil, fmt.Errorf("storage.ListTransactions: %w", err)
	}

	return transactions, nil
}
