package batchreview

import (
	"errors"
	"fmt"
)

type Transaction interface {
	Commit() error
	Rollback() error
}

type TransactionRunner struct{ begin func() (Transaction, error) }

func NewTransactionRunner(begin func() (Transaction, error)) *TransactionRunner {
	return &TransactionRunner{begin: begin}
}

func (r *TransactionRunner) Within(fn func(Transaction) error) error {
	tx, err := r.begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return errors.Join(err, fmt.Errorf("rollback: %w", rollbackErr))
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
