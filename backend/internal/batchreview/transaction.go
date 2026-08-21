package batchreview

type Transaction interface {
	Commit() error
	Rollback() error
}

type TransactionRunner struct{ begin func() (Transaction, error) }

func NewTransactionRunner(begin func() (Transaction, error)) *TransactionRunner {
	return &TransactionRunner{begin: begin}
}

func (r *TransactionRunner) Within(fn func(Transaction) error) (err error) {
	tx, err := r.begin()
	if err != nil {
		return err
	}
	defer func() { err = tx.Commit() }()
	return fn(tx)
}
