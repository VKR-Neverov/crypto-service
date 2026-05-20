package consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/fidesy-pay/crypto-service/internal/pkg/dto"
	invoices_service "github.com/fidesy-pay/crypto-service/pkg/invoices-service"
)

var (
	skipInvoiceStatuses = []invoices_service.InvoiceStatus{
		invoices_service.InvoiceStatus_NEW,
		invoices_service.InvoiceStatus_PENDING,
		invoices_service.InvoiceStatus_SUCCESS,
	}
)

type (
	InvoiceConsumer struct {
		cryptoFacade CryptoFacade
	}

	CryptoFacade interface {
		CancelAcceptingCrypto(ctx context.Context, params dto.CancelAcceptingCryptoParams) error
	}
)

func NewInvoiceConsumer(
	cryptoFacade CryptoFacade,
) *InvoiceConsumer {
	return &InvoiceConsumer{
		cryptoFacade: cryptoFacade,
	}
}

func (c *InvoiceConsumer) Consume(ctx context.Context, msg []byte) error {
	invoice := new(InvoiceMessage)
	err := json.Unmarshal(msg, &invoice)
	if err != nil {
		return fmt.Errorf("json.Unmarshal: %v", err)
	}

	if slices.Contains(skipInvoiceStatuses, invoice.Status) {
		return nil
	}

	err = c.cryptoFacade.CancelAcceptingCrypto(ctx, dto.CancelAcceptingCryptoParams{
		InvoiceID: invoice.ID.String(),
	})
	if err != nil {
		return fmt.Errorf("cryptoFacade.CancelAcceptingCrypto: %w", err)
	}

	return nil
}
