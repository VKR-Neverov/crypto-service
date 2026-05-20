package app

import (
	"context"
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"

	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) AcceptCrypto(ctx context.Context, req *desc.AcceptCryptoRequest) (*desc.AcceptCryptoResponse, error) {
	err := validateAcceptCryptoRequest(req)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	address, err := i.cryptoFacade.AcceptCrypto(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "cryptoFacade.AcceptCrypto: %v", err)
	}

	return &desc.AcceptCryptoResponse{
		Address: address,
	}, nil
}

func validateAcceptCryptoRequest(req *desc.AcceptCryptoRequest) error {
	err := validation.ValidateStruct(
		req,
		validation.Field(&req.Chain, validation.Required),
		validation.Field(&req.Token, validation.Required),
		validation.Field(&req.InvoiceId, validation.Required, is.UUIDv4),
	)
	return err
}
