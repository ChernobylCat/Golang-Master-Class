package db

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// Explanation Test And Go Routine
// 1.2 from the one that our TestTransferTx function is running on,
func TestTransferTx(t *testing.T) {
	store := NewStore(testDb)

	// Next, we will create 2 random accounts using the function createRandomAccount(t)
	// We will send money from account 1 to account 2.
	account1 := createRandomAccount(t)
	account2 := createRandomAccount(t)
	fmt.Println(">> Before >> : ", account1.Balance, account2.Balance)

	// writing database transaction is something we must always be very careful with.
	// It can be easy to write,
	// but can also easily become a nightmare
	// if we don’t handle the concurrency carefully.

	// So the best way to make sure that our transaction works well
	// is to run it with several concurrent go routines.

	// Run n Concurrent Transfer Transactions
	n := 10
	amount := int64(10)

	// Explanation Test And Go Routine
	// 1.3 So there’s no guarantee that it will stop the whole test if a condition is not satisfied.
	// The correct way to verify the error and result is to send them back
	// to the main go routine that our test is running on,
	// and check them from there.
	// To do that, we can use channels.

	// 1.4 Channel is designed to connect concurrent Go routines,
	// and allow them to safely share data with each other without explicit locking.
	// In our case, we need 1 channel to receive the errors,
	// And 1 other channel to receive the TransferTxResult.
	// We use the make keyword to create the channel.
	errs := make(chan error)
	results := make(chan TransferTxResult)

	for i := 0; i < n; i++ {

		// 2.1 Solving Deadlock
		txName := fmt.Sprintf("tx %d", i+1)

		// Explanation Test And Go Routine
		// 1.1 Because this function is running inside a different go routine
		go func() {
			ctx := context.WithValue(context.Background(), txKey, txName)
			result, err := store.TransferTx(ctx, TransferTxParams{
				FromAccountID: account1.ID,
				ToAccountID:   account2.ID,
				Amount:        amount,
			})

			// 1.5 Now, inside the go routine,
			// we can send error to the errors channel using this arrow operator,
			// The channel should be on the left,
			// and data to be sent should be on the right of the arrow operator.
			errs <- err
			results <- result
		}()
	}

	// 1.6 Then, we will check these errors and results from outside
	// We simply run a for loop of n iterations,
	// To receive the error from the channel,
	// we use the same arrow operator,
	// But this time, the channel is on the right of the arrow,
	// and the variable to store the received data is on the left.
	// Check Results
	existed := make(map[int]bool)
	for i := 0; i < n; i++ {
		err := <-errs
		require.NoError(t, err)

		result := <-results
		require.NotEmpty(t, result)

		// Check Transfer
		transfer := result.Transfer
		require.NotEmpty(t, transfer)
		require.Equal(t, account1.ID, transfer.FromAccountID)
		require.Equal(t, account2.ID, transfer.ToAccountID)
		require.Equal(t, amount, transfer.Amount)
		require.NotZero(t, transfer.ID)
		require.NotZero(t, transfer.CreatedAt)

		// Now to be sure that a transfer record is really created in the database,
		// We should call store.GetTransfer() to find the record with ID equals to transfer.ID
		_, err = store.GetTransfer(context.Background(), transfer.ID)
		require.NoError(t, err)

		// Check Entries ( FromEntry )
		// The Account A Money Out
		fromEntry := result.FromEntry
		require.NotEmpty(t, fromEntry)
		require.Equal(t, account1.ID, fromEntry.AccountID)
		require.Equal(t, -amount, fromEntry.Amount)
		require.NotZero(t, fromEntry.ID)
		require.NotZero(t, fromEntry.CreatedAt)

		// We also try to get the account entry from the database
		// to make sure that it’s really got created.
		_, err = store.GetEntry(context.Background(), fromEntry.ID)
		require.NoError(t, err)

		// Check Entries ( ToEntry )
		// The Account B Money In
		toEntry := result.ToEntry
		require.NotEmpty(t, toEntry)
		require.Equal(t, account2.ID, toEntry.AccountID)
		require.Equal(t, amount, toEntry.Amount)
		require.NotZero(t, toEntry.ID)
		require.NotZero(t, toEntry.CreatedAt)

		// We also try to get the account entry from the database
		// to make sure that it’s really got created.
		_, err = store.GetEntry(context.Background(), toEntry.ID)
		require.NoError(t, err)

		// Check Accounts -> Where Money is Going Out
		fromAccount := result.FromAccount
		require.NotEmpty(t, fromAccount)
		require.Equal(t, account1.ID, fromAccount.ID)

		// Check Accounts -> Where Money is Going In
		toAccount := result.ToAccount
		require.NotEmpty(t, toAccount)
		require.Equal(t, account2.ID, toAccount.ID)

		// Check Account's Balance
		fmt.Println(">> Tx >> : ", fromAccount.Balance, toAccount.Balance)
		diff1 := account1.Balance - fromAccount.Balance
		diff2 := toAccount.Balance - account2.Balance
		require.Equal(t, diff1, diff2)
		require.True(t, diff1 > 0)
		require.True(t, diff1%amount == 0)

		k := int(diff1 / amount)
		require.True(t, k >= 1 && k <= n)
		require.NotContains(t, existed, k)
		existed[k] = true
	}

	// Check The Final Updated Balances
	updatedAccount1, err := testQueries.GetAccount(context.Background(), account1.ID)
	require.NoError(t, err)

	updatedAccount2, err := testQueries.GetAccount(context.Background(), account2.ID)
	require.NoError(t, err)

	fmt.Println(">> After >> : ", updatedAccount1.Balance, updatedAccount2.Balance)
	require.Equal(t, account1.Balance-int64(n)*amount, updatedAccount1.Balance)
	require.Equal(t, account2.Balance+int64(n)*amount, updatedAccount2.Balance)
}
