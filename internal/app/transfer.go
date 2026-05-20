package app

import (
	"context"
	"github.com/fidesy-pay/crypto-service/internal/pkg/dto"
	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) Transfer(ctx context.Context, req *desc.TransferRequest) (*desc.TransferResponse, error) {
	err := validateTransferRequest(req)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	transactionHash, err := i.cryptoFacade.Transfer(ctx, dto.TransferParams{
		ClientID:         req.GetClientId(),
		InvoiceID:        req.GetInvoiceId(),
		ReceiverAddress:  req.GetReceiverAddress(),
		ReceiverClientID: req.GetReceiverClientId(),
		GasLimit:         req.GetGasLimit(),
		GasPrice:         req.GetGasPrice(),
		Amount:           req.GetAmount(),
		Chain:            req.GetChain(),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "cryptoFacade.Transfer: %v", err)
	}

	return &desc.TransferResponse{
		TransactionHash: transactionHash,
	}, nil
}

func validateTransferRequest(req *desc.TransferRequest) error {
	err := validation.ValidateStruct(
		req,
		validation.Field(&req.ClientId, validation.Required, is.UUIDv4),
	)
	return err
}
