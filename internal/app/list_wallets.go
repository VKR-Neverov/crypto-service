package app

import (
	"context"
	"errors"
	"github.com/fidesy-pay/crypto-service/internal/pkg/model"
	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) ListWallets(ctx context.Context, req *desc.ListWalletsRequest) (*desc.ListWalletsResponse, error) {
	err := validateListWalletsRequest(req)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	wallets, err := i.cryptoFacade.ListWallets(ctx, req.GetFilter())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "cryptoFacade.ListWallets: %v", err)
	}

	return &desc.ListWalletsResponse{
		Wallets: model.WalletsToProto(wallets),
	}, nil
}

func validateListWalletsRequest(req *desc.ListWalletsRequest) error {
	if req == nil || req.Filter == nil {
		return errors.New("filter is required")
	}

	return nil
}
