package wallet

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/google/uuid"

	"github.com/hesamMirzaie/go-payment/internal/platform/apperr"
	"github.com/hesamMirzaie/go-payment/internal/wallet/walletdb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Public wallet types expose the database models and account creation inputs.
type (
	Account        = walletdb.Account
	AccountBalance = walletdb.AccountBalance
	Entry          = walletdb.Entry
	NewAccount     = walletdb.CreateAccountParams
	Direction      = walletdb.EntryDirection
	Kind           = walletdb.AccountKind
)

// Debit and Credit are the ledger's supported entry directions.
const (
	Debit  = walletdb.EntryDirectionDebit
	Credit = walletdb.EntryDirectionCredit

	KindWallet = walletdb.AccountKindWallet
	KindSystem = walletdb.AccountKindSystem
)

// ErrAccountNotFound is returned when an account does not exist. It wraps
// apperr.ErrNotFound, so the HTTP layer answers with a 404.
var ErrAccountNotFound = fmt.Errorf("account %w", apperr.ErrNotFound)

// ErrAccountExists is returned when an account would break a uniqueness rule:
// one wallet per owner and currency, one system account per name and currency
var ErrAccountExists = fmt.Errorf("%w: account already exists", apperr.ErrConflict)

// Store provides wallet operations using PostgreSQL.
type Store struct {
	pool *pgxpool.Pool
	q    *walletdb.Queries
}

// NewStore creates a wallet store backed by the given PostgreSQL connection pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: walletdb.New(pool)}
}

// CreateAccount persists a new account and wraps any database error with context.
func (s *Store) CreateAccount(ctx context.Context, a NewAccount) (Account, error) {
	acc, err := s.q.CreateAccount(ctx, a)
	if isUniqueViolation(err) {
		return Account{}, ErrAccountExists
	}

	if err != nil {
		return Account{}, fmt.Errorf("create Account: %w", err)
	}
	return acc, nil
}

// Account retrieves an account by ID, returning ErrAccountNotFound when absent.
func (s *Store) Account(ctx context.Context, id uuid.UUID) (Account, error) {
	acc, err := s.q.GetAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("get account %s: %w", id, err)
	}
	return acc, nil
}

// SystemAccount returns one of our own accounts by name and currency, like the
// settlement account for USD.
func (s *Store) SystemAccount(ctx context.Context, name, currency string) (Account, error) {
	acc, err := s.q.GetSystemAccount(ctx, walletdb.GetSystemAccountParams{Name: name, Currency: currency})
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("get system account %s %s: %w", name, currency, err)
	}
	return acc, nil
}

// Balance retrieves the current calculated balance for an account.
func (s *Store) Balance(ctx context.Context, id uuid.UUID) (AccountBalance, error) {
	balance, err := s.q.GetAccountBalance(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return AccountBalance{}, ErrAccountNotFound
	}
	if err != nil {
		return AccountBalance{}, fmt.Errorf("get balance %s: %w", id, err)
	}
	return balance, nil
}

// Entries lists an account's ledger entries newest first, using before as the paging cursor.
func (s *Store) Entries(ctx context.Context, id uuid.UUID, before int64, limit int32) ([]Entry, error) {
	if before <= 0 {
		before = math.MaxInt64
	}
	entries, err := s.q.ListEntriesByAccount(ctx, walletdb.ListEntriesByAccountParams{
		AccountID: id,
		BeforeID:  before,
		PageSize:  limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list entries %s: %w", id, err)
	}
	return entries, nil
}

// isUniqueViolation report whether err is Postgres rejection a duplicate.
func isUniqueViolation(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == "23505" //unique_violation
}
