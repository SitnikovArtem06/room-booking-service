package tx

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}

type pgxTxManager struct {
	dbpool *pgxpool.Pool
}

func NewPgxTxManager(pool *pgxpool.Pool) TransactionManager {
	return &pgxTxManager{dbpool: pool}
}

type txKey struct{}

func (p *pgxTxManager) WithinTx(parent context.Context, fn func(ctx context.Context) error) error {
	if tx, ok := parent.Value(txKey{}).(pgx.Tx); ok && tx != nil {
		return fn(parent)
	}

	tx, err := p.dbpool.Begin(parent)
	if err != nil {
		return err
	}

	ctx := context.WithValue(parent, txKey{}, tx)
	defer func() {
		if rec := recover(); rec != nil {
			if rbErr := tx.Rollback(parent); rbErr != nil {
				_ = rbErr
			}
			panic(rec)
		}
	}()

	err = fn(ctx)
	if err != nil {
		if rbErr := tx.Rollback(parent); rbErr != nil {
			_ = rbErr
		}
		return err
	}

	return tx.Commit(parent)
}

func (p *pgxTxManager) Connection(ctx context.Context) DB {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok && tx != nil {
		return tx
	}

	return p.dbpool
}
