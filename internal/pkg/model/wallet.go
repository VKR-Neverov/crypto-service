package model

import (
	"time"

	desc "github.com/fidesy-pay/crypto-service/pkg/crypto-service"
	"github.com/google/uuid"
)

type Wallet struct {
	ID         uuid.UUID `db:"id"`
	PublicKey  string    `db:"public_key"`
	PrivateKey string    `db:"private_key"`
	Chain      string    `db:"chain"`
	CreatedAt  time.Time `db:"created_at"`
	ClientID   uuid.UUID
	Balance    float64
}

type ClientWallet struct {
	ID       uuid.UUID `db:"id"`
	WalletID uuid.UUID `db:"wallet_id"`
	ClientID uuid.UUID `db:"client_id"`
}

func (w *Wallet) TableName() string {
	return "wallets"
}

func (w *Wallet) InsertMap() map[string]interface{} {
	if w == nil {
		return nil
	}

	return map[string]interface{}{
		"public_key":  w.PublicKey,
		"private_key": w.PrivateKey,
		"chain":       w.Chain,
	}
}

func (w *Wallet) Proto() *desc.Wallet {
	if w == nil {
		return nil
	}

	return &desc.Wallet{
		Address:  w.PublicKey,
		Balance:  w.Balance,
		Chain:    w.Chain,
		ClientId: w.ClientID.String(),
	}
}

func WalletsToProto(wallets []*Wallet) []*desc.Wallet {
	if wallets == nil {
		return []*desc.Wallet{}
	}

	result := make([]*desc.Wallet, len(wallets))
	for i := 0; i < len(wallets); i++ {
		result[i] = wallets[i].Proto()
	}

	return result
}
