package storage

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/fidesy-pay/crypto-service/internal/pkg/model"
	"github.com/fidesy/sdk/common/postgres"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type ListWalletsFilter struct {
	ClientIDIn  []string
	InvoiceIDIn []string
	ChainIn     []string
	AddressIn   []string
}

func (s *Storage) ListWallets(ctx context.Context, filter ListWalletsFilter) ([]*model.Wallet, error) {
	query := postgres.Builder().
		Select(walletFields).
		From(walletsTable)

	if len(filter.ChainIn) > 0 {
		query = query.Where(sq.Eq{
			"chain": filter.ChainIn,
		})
	}

	if len(filter.ClientIDIn) > 0 {
		query = query.
			Join("clients_wallets ON wallets.id=clients_wallets.wallet_id").
			Where(sq.Eq{
				"clients_wallets.client_id": filter.ClientIDIn,
			})
	}

	if len(filter.InvoiceIDIn) > 0 {
		query = query.
			Join("invoices_wallets iw ON wallets.id=iw.wallet_id").
			Where(sq.Eq{
				"iw.invoice_id": filter.InvoiceIDIn,
			})
	}

	if len(filter.AddressIn) > 0 {
		query = query.
			Where(sq.Eq{
				"wallets.public_key": filter.AddressIn,
			})
	}

	wallets, err := postgres.Select[model.Wallet](ctx, s.pool, query)
	if err != nil {
		return nil, err
	}

	walletsIDs := lo.Map(wallets, func(wallet *model.Wallet, _ int) uuid.UUID {
		return wallet.ID
	})

	clientWallets, err := s.listClientsWallets(ctx, walletsIDs)
	if err != nil {
		return nil, fmt.Errorf("listClientsWallets: %w", err)
	}

	clientIDByWalletID := lo.SliceToMap(clientWallets, func(clientWallet *model.ClientWallet) (uuid.UUID, uuid.UUID) {
		return clientWallet.WalletID, clientWallet.ClientID
	})

	for i := range wallets {
		wallets[i].ClientID = clientIDByWalletID[wallets[i].ID]
	}

	return wallets, nil
}

func (s *Storage) CreateWallet(ctx context.Context, wallet *model.Wallet) (*model.Wallet, error) {
	query := postgres.Builder().
		Insert(walletsTable).
		SetMap(wallet.InsertMap()).
		Suffix("RETURNING id")

	return postgres.Exec[model.Wallet](ctx, s.pool, query)
}

func (s *Storage) CreateInvoiceWallet(ctx context.Context, invoiceID, walletID string) error {
	query := postgres.Builder().
		Insert("invoices_wallets").
		SetMap(map[string]interface{}{
			"invoice_id": invoiceID,
			"wallet_id":  walletID,
		})

	_, err := postgres.Exec[model.Wallet](ctx, s.pool, query)
	if errors.Is(err, postgres.ErrNotFound) {
		return nil
	}

	return err
}

func (s *Storage) CreateClientWallet(ctx context.Context, clientID, walletID string) error {
	query := postgres.Builder().
		Insert("clients_wallets").
		SetMap(map[string]interface{}{
			"client_id": clientID,
			"wallet_id": walletID,
		})

	_, err := postgres.Exec[model.Wallet](ctx, s.pool, query)
	if errors.Is(err, postgres.ErrNotFound) {
		return nil
	}

	return err
}

func (s *Storage) listClientsWallets(ctx context.Context, walletsIDs []uuid.UUID) ([]*model.ClientWallet, error) {
	query := postgres.Builder().
		Select("id, wallet_id, client_id").
		From("clients_wallets").
		Where(sq.Eq{
			"wallet_id": walletsIDs,
		})

	return postgres.Select[model.ClientWallet](ctx, s.pool, query)
}
