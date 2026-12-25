package publicTreasury

import (
	"context"
	"net/url"
	"strconv"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/publicTreasury/types"
)

// TransactionHistoryOption is an interface that extends internal.Option to provide options specific to the public treasury transaction history endpoint.
type TransactionHistoryOption interface {
	internal.Option

	IsTransactionHistoryOption()
}

// WithTransactionHistoryPerPage returns a TransactionHistoryOption that sets the number of transactions returned per page.
func WithTransactionHistoryPerPage(perPage int) TransactionHistoryOption {
	return transactionHistoryPerPageOption{perPage}
}

// WithTransactionHistoryPage returns a TransactionHistoryOption that sets the page of transactions to return.
func WithTransactionHistoryPage(page int) TransactionHistoryOption {
	return transactionHistoryPageOption{page}
}

// WithTransactionHistoryOrder returns a TransactionHistoryOption that sets the sort order for transactions.
func WithTransactionHistoryOrder(order string) TransactionHistoryOption {
	return transactionHistoryOrderOption{order}
}

// WithTransactionHistoryCoinIDs returns a TransactionHistoryOption that filters transactions by comma-separated coin IDs.
func WithTransactionHistoryCoinIDs(coinIDs string) TransactionHistoryOption {
	return transactionHistoryCoinIDsOption{coinIDs}
}

// PublicTreasuryTransactionHistory allows you to query public companies' or governments' cryptocurrency transaction history by entity ID.
func (c *PublicTreasuryClient) PublicTreasuryTransactionHistory(ctx context.Context, entityID string, options ...TransactionHistoryOption) (*types.TransactionHistory, error) {
	params := url.Values{}
	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.Get[types.TransactionHistory](ctx, c, c.URL, params, "/public_treasury/%s/transaction_history", entityID)
}

type transactionHistoryPerPageOption struct{ perPage int }

func (o transactionHistoryPerPageOption) Apply(v *url.Values) {
	v.Set("per_page", strconv.Itoa(o.perPage))
}

func (o transactionHistoryPerPageOption) IsTransactionHistoryOption() {}

type transactionHistoryPageOption struct{ page int }

func (o transactionHistoryPageOption) Apply(v *url.Values) {
	v.Set("page", strconv.Itoa(o.page))
}

func (o transactionHistoryPageOption) IsTransactionHistoryOption() {}

type transactionHistoryOrderOption struct{ order string }

func (o transactionHistoryOrderOption) Apply(v *url.Values) {
	v.Set("order", o.order)
}

func (o transactionHistoryOrderOption) IsTransactionHistoryOption() {}

type transactionHistoryCoinIDsOption struct{ coinIDs string }

func (o transactionHistoryCoinIDsOption) Apply(v *url.Values) {
	v.Set("coin_ids", o.coinIDs)
}

func (o transactionHistoryCoinIDsOption) IsTransactionHistoryOption() {}
