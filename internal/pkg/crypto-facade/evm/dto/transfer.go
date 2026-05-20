package evmdto

type TransferParams struct {
	SenderPrivateKey  string
	ReceiverPublicKey string
	Amount            int64
	GasPrice          uint64
	GasLimit          uint64
}
