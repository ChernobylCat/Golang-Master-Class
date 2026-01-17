package db

import (
	"context"
	"database/sql"
	"fmt"
)

// Store Provides All Functions to Execute db Queries And Transactions
type Store interface {
	Querier
	TransferTx(ctx context.Context, arg TransferTxParams) (TransferTxResult, error)
}

// SQLStore Provides All Functions to Execute SQL Queries And Transactions
type SQLStore struct {
	// This is Called Composition
	// and it is the preferred way to extend struct functionality in Golang instead of inheritance.
	// By embedding Queries inside Store,
	// All individual query functions provided by Queries will be available to Store.
	// And we can support transaction by adding more functions to that new struct.
	*Queries

	// In order to do so, we need the Store to have a sql.DB object.
	// because it is required to create a new db transaction.
	db *sql.DB
}

// NewStore Created a New Store
func NewStore(db *sql.DB) Store {
	return &SQLStore{
		db:      db,
		Queries: New(db),
	}
}

// execTx Executes a Function Within a Database Transaction
// Note that this function is unexported
// (it starts with a lowercase letter e),
// because we don’t want external package to call it directly.
func (store *SQLStore) execTx(ctx context.Context, fn func(*Queries) error) error {
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	q := New(tx)

	err = fn(q)
	if err != nil {
		// Rollback
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx err: %v, rb err: %v", err, rbErr)
		}
		return err
	}
	return tx.Commit()
}

// TransferTxParams Contains The Input Parameters of The Transfer Transaction
type TransferTxParams struct {
	FromAccountID int64 `json:"from_account_id"`
	ToAccountID   int64 `json:"to_account_id"`
	Amount        int64 `json:"amount"`
}

// TransferTxResult is The Result of The Transfer Transaction
type TransferTxResult struct {
	Transfer    Transfer `json:"transfer"`
	FromAccount Account  `json:"from_account"`
	ToAccount   Account  `json:"to_account"`
	FromEntry   Entry    `json:"from_entry"`
	ToEntry     Entry    `json:"to_entry"`
}

var txKey = struct{}{}

// TransferTx Performs a Money Transfer From One Account to The Other.
// It Creates a Transfer Record, Add Account Entries, And Update Account's Balance Within a Single Database Transaction
func (store *SQLStore) TransferTx(ctx context.Context, arg TransferTxParams) (TransferTxResult, error) {
	var result TransferTxResult

	err := store.execTx(ctx, func(q *Queries) error {
		var err error

		txName := ctx.Value(txKey)
		fmt.Println(txName, "Create Transfer")

		// Insert Transfer
		result.Transfer, err = q.InsertTransfer(ctx, InsertTransferParams{
			FromAccountID: arg.FromAccountID,
			ToAccountID:   arg.ToAccountID,
			Amount:        arg.Amount,
		})

		// If error is not nil, we just return it
		// so that the transaction will be rolled back.
		if err != nil {
			return err
		}

		// Insert Entry For Account A Send a Money to Account B
		// That's Why The Amount is Minus
		// fmt.Println(txName, "Create Entry 1")
		result.FromEntry, err = q.CreateEntry(ctx, CreateEntryParams{
			AccountID: arg.FromAccountID,
			Amount:    -arg.Amount,
		})

		// If error is not nil, we just return it
		// so that the transaction will be rolled back.
		if err != nil {
			return err
		}

		// Insert Entry For Account B Get Remittances From Account A
		// fmt.Println(txName, "Create Entry 2")
		result.ToEntry, err = q.CreateEntry(ctx, CreateEntryParams{
			AccountID: arg.ToAccountID,
			Amount:    arg.Amount,
		})

		// If error is not nil, we just return it
		// so that the transaction will be rolled back.
		if err != nil {
			return err
		}

		// TODO: Update Account's Balance
		// Get Account, Then Update its Balance

		// Account 1 is The Money Out
		result.FromAccount, err = q.AddAccountBalance(ctx, AddAccountBalanceParams{
			ID:     arg.FromAccountID,
			Amount: -arg.Amount,
		})
		if err != nil {
			return err
		}

		// Account 2 is The Money In
		result.ToAccount, err = q.AddAccountBalance(ctx, AddAccountBalanceParams{
			ID:     arg.ToAccountID,
			Amount: arg.Amount,
		})
		if err != nil {
			return err
		}

		return nil

	})

	return result, err
}
