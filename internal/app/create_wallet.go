package app

import (
	"context"
	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) CreateWallet(ctx context.Context, req *desc.CreateWalletRequest) (*desc.Wallet, error) {
	err := validateCreateWalletRequest(req)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	wallet, err := i.cryptoFacade.CreateWallet(ctx, req.GetClientId())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "cryptoFacade.CreateWallet: %v", err)
	}

	return wallet.Proto(), nil
}

func validateCreateWalletRequest(req *desc.CreateWalletRequest) error {
	err := validation.ValidateStruct(
		req,
		validation.Field(&req.ClientId, validation.Required, is.UUIDv4),
	)
	return err
}
