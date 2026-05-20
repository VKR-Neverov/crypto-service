package dto

type TransferParams struct {
	ClientID string

	InvoiceID        string
	ReceiverAddress  string
	ReceiverClientID string

	GasLimit uint64
	GasPrice uint64

	Amount float64
	Chain  string
}
