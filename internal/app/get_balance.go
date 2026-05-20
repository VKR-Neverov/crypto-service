package app

import (
	"context"
	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	validation "github.com/go-ozzo/ozzo-validation"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetBalance(ctx context.Context, req *desc.GetBalanceRequest) (*desc.GetBalanceResponse, error) {
	err := validateGetBalanceRequest(req)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	balance, err := i.cryptoFacade.GetBalance(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "cryptoFacade.GetBalance: %v", err)
	}

	return &desc.GetBalanceResponse{
		Balance: balance,
	}, nil
}

func validateGetBalanceRequest(req *desc.GetBalanceRequest) error {
	err := validation.ValidateStruct(
		req,
		validation.Field(&req.Address, validation.Required),
		validation.Field(&req.Token, validation.Required),
		validation.Field(&req.Chain, validation.Required),
	)
	return err
}
