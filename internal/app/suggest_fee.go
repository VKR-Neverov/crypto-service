package app

import (
	"context"
	"github.com/fidesy-pay/crypto-service/internal/pkg/dto"
	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	validation "github.com/go-ozzo/ozzo-validation"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) SuggestFee(ctx context.Context, req *desc.SuggestFeeRequest) (*desc.SuggestFeeResponse, error) {
	err := validateSuggestfeeRequest(req)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	fee, err := i.cryptoFacade.SuggestFee(ctx, dto.SuggestFeeParams{
		Chain:    req.GetChain(),
		GasLimit: req.GetGasLimit(),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "cryptoFacade.SuggestFee: %v", err)
	}

	return &desc.SuggestFeeResponse{
		Fee: fee,
	}, nil
}

func validateSuggestfeeRequest(req *desc.SuggestFeeRequest) error {
	err := validation.ValidateStruct(
		req,
		validation.Field(&req.Chain, validation.Required),
	)
	return err
}
