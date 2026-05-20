package dto

type ListTransactionsParams struct {
	Filter  ListTransactionsFilter
	Page    uint64
	PerPage uint64
}

type ListTransactionsFilter struct {
	AddressIn  []string
	ClientIDIn []string
}
