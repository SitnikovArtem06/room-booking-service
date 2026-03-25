package tx

import "context"

type TransactionManager interface {
	WithinTx(parent context.Context, fn func(ctx context.Context) error) error
	Connection(ctx context.Context) DB
}
