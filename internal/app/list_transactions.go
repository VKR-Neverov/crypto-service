package app

import (
	"context"
	"errors"

	"github.com/fidesy-pay/crypto-service/internal/pkg/dto"
	"github.com/fidesy-pay/crypto-service/internal/pkg/model"
	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) ListTransactions(ctx context.Context, req *desc.ListTransactionsRequest) (*desc.ListTransactionsResponse, error) {
	err := validateListTransactionsRequest(req)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	transactions, err := i.cryptoFacade.ListTransactions(ctx, dto.ListTransactionsParams{
		Filter: dto.ListTransactionsFilter{
			AddressIn:  req.Filter.AddressIn,
			ClientIDIn: req.Filter.ClientIdIn,
		},
		Page:    req.GetPage(),
		PerPage: req.GetPerPage(),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "cryptoFacade.ListTransactions: %v", err)
	}

	return &desc.ListTransactionsResponse{
		Transactions: model.TransactionsToProto(transactions),
	}, nil
}

func validateListTransactionsRequest(req *desc.ListTransactionsRequest) error {
	if req == nil || req.Filter == nil {
		return errors.New("filter is required")
	}

	return nil
}
