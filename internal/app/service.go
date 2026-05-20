package app

import (
	"context"

	"github.com/fidesy-pay/crypto-service/internal/pkg/dto"
	"github.com/fidesy-pay/crypto-service/internal/pkg/model"
	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	"google.golang.org/grpc"
)

type (
	Implementation struct {
		desc.UnimplementedCryptoServiceServer

		cryptoFacade CryptoFacade
	}

	CryptoFacade interface {
		AcceptCrypto(ctx context.Context, req *desc.AcceptCryptoRequest) (string, error)
		Transfer(ctx context.Context, params dto.TransferParams) (string, error)
		CreateWallet(ctx context.Context, clientID string) (*model.Wallet, error)
		ListWallets(ctx context.Context, filter *desc.ListWalletsRequest_Filter) ([]*model.Wallet, error)
		GetBalance(ctx context.Context, req *desc.GetBalanceRequest) (float64, error)
		SuggestGasPrice(ctx context.Context, chain string) (uint64, error)
		SuggestFee(ctx context.Context, params dto.SuggestFeeParams) (uint64, error)
		ListTransactions(ctx context.Context, params dto.ListTransactionsParams) ([]*model.Transaction, error)
	}
)

func New(
	cryptoFacade CryptoFacade,
) *Implementation {
	return &Implementation{
		cryptoFacade: cryptoFacade,
	}
}

func (i *Implementation) GetDescription() *grpc.ServiceDesc {
	return &desc.CryptoService_ServiceDesc
}
