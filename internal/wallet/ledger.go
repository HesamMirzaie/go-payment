package wallet

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/hesamMirzaie/go-payment/internal/wallet/walletdb"
)

// Posting describes one debit or credit applied to an account.
type Posting struct {
	AccountID uuid.UUID
	Direction Direction
	Amount    int64
	Currency  string
}

// NewTransaction contains the journal description and its ledger postings.
type NewTransaction struct {
	Description string
	Posting     []Posting
}

// Transaction combines the journal record with the entries written for it.
type Transaction struct {
	walletdb.Transaction
	Entries []Entry `json:"entries"`
}

// inTx runs fn with transaction-scoped queries and commits only if fn succeeds.
func (s *Store) inTx(ctx context.Context, fn func(q *walletdb.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// PostTransaction writes a journal and all its postings atomically.
func (s *Store) PostTransaction(ctx context.Context, nt NewTransaction) (Transaction, error) {
	var posted Transaction

	err := s.inTx(ctx, func(q *walletdb.Queries) error {
		// Create transaction journal
		journal, err := q.CreateTransaction(ctx, nt.Description)
		if err != nil {
			return fmt.Errorf("insert transaction: %w", err)
		}

		posted.Transaction = journal

		// Create transaction entries
		for _, p := range nt.Posting {
			entry, err := q.CreateEntry(ctx, walletdb.CreateEntryParams{
				TransactionID: journal.ID,
				AccountID:     p.AccountID,
				Direction:     p.Direction,
				Amount:        p.Amount,
				Currency:      p.Currency,
			})
			if err != nil {
				return fmt.Errorf("insert entry: %w", err)
			}

			posted.Entries = append(posted.Entries, entry)
		}

		return nil
	})

	if err != nil {
		return Transaction{}, fmt.Errorf("post transaction: %w", err)
	}

	return posted, nil
}
