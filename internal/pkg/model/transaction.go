package model

import (
	"time"

	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Transaction struct {
	ID          uuid.UUID `db:"id" json:"id"`
	FromAddress string    `db:"from_address" json:"from_address"`
	ToAddress   string    `db:"to_address" json:"to_address"`
	Amount      int64     `db:"amount" json:"amount"`
	Chain       string    `db:"chain" json:"chain"`
	Token       string    `db:"token" json:"token"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	Hash        string    `db:"hash" json:"hash"`
}

func (t *Transaction) TableName() string {
	return "transactions"
}

func (t *Transaction) Proto() *desc.Transaction {
	if t == nil {
		return nil
	}

	return &desc.Transaction{
		Id: t.ID.String(),
		FromAddress: t.FromAddress,
		ToAddress: t.ToAddress,
		Amount: uint64(t.Amount),
		Chain: t.Chain,
		Token: t.Token,
		Hash: t.Hash,
		CreatedAt: timestamppb.New(t.CreatedAt),
	}
}

func TransactionsToProto(transactions []*Transaction) []*desc.Transaction {
	if transactions == nil {
		return []*desc.Transaction{}
	}

	result := make([]*desc.Transaction, len(transactions))
	for i := 0; i < len(transactions); i++ {
		result[i] = transactions[i].Proto()
	}

	return result
}
