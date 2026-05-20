package storage

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/fidesy-pay/crypto-service/internal/pkg/model"
	"github.com/fidesy/sdk/common/postgres"
)

func (s *Storage) CreateTransaction(ctx context.Context, tx *model.Transaction) (*model.Transaction, error) {
	query := postgres.Builder().
		Insert(transactionsTable).
		SetMap(map[string]interface{}{
			"from_address": tx.FromAddress,
			"to_address":   tx.ToAddress,
			"amount":       tx.Amount,
			"chain":        tx.Chain,
			"token":        tx.Token,
			"hash":         tx.Hash,
		}).
		Suffix(fmt.Sprintf("RETURNING %s", transactionFields))

	var txModel model.Transaction
	if err := postgres.ExecWithOutbox(ctx, s.pool, &txModel, query); err != nil {
		return nil, err
	}

	return &txModel, nil
}

type ListTransactionsFilter struct {
	AddressIn []string
}

func (s *Storage) ListTransactions(ctx context.Context, filter ListTransactionsFilter, pagination postgres.Pagination) ([]*model.Transaction, error) {
	query := postgres.Builder().
		Select(transactionFields).
		From(transactionsTable)

	if len(filter.AddressIn) > 0 {
		query = query.Where(sq.Or{
			sq.Eq{
				"from_address": filter.AddressIn,
			},
			sq.Eq{
				"to_address": filter.AddressIn,
			},
		})
	}

	query = query.OrderBy("created_at DESC")

	query = query.
		Limit(pagination.Limit()).
		Offset(pagination.Offset())

	return postgres.Select[model.Transaction](ctx, s.pool, query)
}
