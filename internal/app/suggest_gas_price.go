package app

import (
	"context"
	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	validation "github.com/go-ozzo/ozzo-validation"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) SuggestGasPrice(ctx context.Context, req *desc.SuggestGasPriceRequest) (*desc.SuggestGasPriceResponse, error) {
	err := validateSuggestGasPriceRequest(req)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	gasPrice, err := i.cryptoFacade.SuggestGasPrice(ctx, req.GetChain())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "cryptoFacade.SuggestGasPrice: %v", err)
	}

	return &desc.SuggestGasPriceResponse{
		Price: gasPrice,
	}, nil
}

func validateSuggestGasPriceRequest(req *desc.SuggestGasPriceRequest) error {
	err := validation.ValidateStruct(
		req,
		validation.Field(&req.Chain, validation.Required),
	)
	return err
}
