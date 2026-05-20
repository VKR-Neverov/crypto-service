package storage

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/fidesy-pay/crypto-service/internal/pkg/model"
)

var (
	walletsTable      = (&model.Wallet{}).TableName()
	transactionsTable = (&model.Transaction{}).TableName()

	walletFields      = modelColumns(&model.Wallet{})
	transactionFields = modelColumns(&model.Transaction{})
)

type Model interface {
	TableName() string
}

func modelColumns(m Model) string {
	dbTags := make([]string, 0)

	dataType := reflect.TypeOf(m)

	if dataType.Kind() != reflect.Pointer {
		return ""
	}

	data := dataType.Elem()

	for i := 0; i < data.NumField(); i++ {
		field := data.Field(i)
		dbTag := field.Tag.Get("db")
		if dbTag == "" || dbTag == "-" {
			continue
		}

		dbTags = append(dbTags, fmt.Sprintf("%s.%s", m.TableName(), dbTag))
	}

	return strings.Join(dbTags, ",")
}
