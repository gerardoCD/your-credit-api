package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/darient/credit-service/internal/domain"
)

// BankRepo implements domain.BankRepository using PostgreSQL.
type BankRepo struct {
	pool *pgxpool.Pool
}

// NewBankRepo creates a new PostgreSQL-backed bank repository.
func NewBankRepo(pool *pgxpool.Pool) *BankRepo {
	return &BankRepo{pool: pool}
}

// Create inserts a new bank into the database.
func (r *BankRepo) Create(ctx context.Context, b *domain.Bank) error {
	b.ID = uuid.New()
	query := `INSERT INTO banks (id, name, type) VALUES ($1, $2, $3)`

	_, err := r.pool.Exec(ctx, query, b.ID, b.Name, b.Type)
	if err != nil {
		return fmt.Errorf("creating bank: %w", err)
	}
	return nil
}

// GetByID retrieves a bank by its UUID.
func (r *BankRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Bank, error) {
	query := `SELECT id, name, type FROM banks WHERE id = $1`

	b := &domain.Bank{}
	err := r.pool.QueryRow(ctx, query, id).Scan(&b.ID, &b.Name, &b.Type)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewNotFoundError("bank", id)
	}
	if err != nil {
		return nil, fmt.Errorf("getting bank %s: %w", id, err)
	}
	return b, nil
}

// List retrieves a paginated list of banks and the total count.
func (r *BankRepo) List(ctx context.Context, limit, offset int) ([]*domain.Bank, int64, error) {
	var total int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM banks`).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting banks: %w", err)
	}

	query := `SELECT id, name, type FROM banks ORDER BY name LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("listing banks: %w", err)
	}
	defer rows.Close()

	var banks []*domain.Bank
	for rows.Next() {
		b := &domain.Bank{}
		if err := rows.Scan(&b.ID, &b.Name, &b.Type); err != nil {
			return nil, 0, fmt.Errorf("scanning bank row: %w", err)
		}
		banks = append(banks, b)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating bank rows: %w", err)
	}

	return banks, total, nil
}
