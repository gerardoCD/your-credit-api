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

// CreditRepo implements domain.CreditRepository using PostgreSQL.
type CreditRepo struct {
	pool *pgxpool.Pool
}

// NewCreditRepo creates a new PostgreSQL-backed credit repository.
func NewCreditRepo(pool *pgxpool.Pool) *CreditRepo {
	return &CreditRepo{pool: pool}
}

// Create inserts a new credit application into the database.
func (r *CreditRepo) Create(ctx context.Context, c *domain.Credit) error {
	c.ID = uuid.New()
	c.Status = domain.CreditStatusPending

	query := `
		INSERT INTO credits (id, client_id, bank_id, min_payment, max_payment, term_months, credit_type, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at`

	err := r.pool.QueryRow(ctx, query,
		c.ID, c.ClientID, c.BankID, c.MinPayment, c.MaxPayment,
		c.TermMonths, c.CreditType, c.Status,
	).Scan(&c.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating credit: %w", err)
	}
	return nil
}

// GetByID retrieves a credit application by its UUID.
func (r *CreditRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Credit, error) {
	query := `
		SELECT id, client_id, bank_id, min_payment, max_payment, term_months,
		       credit_type, status, created_at
		FROM credits WHERE id = $1`

	c := &domain.Credit{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.ClientID, &c.BankID, &c.MinPayment, &c.MaxPayment,
		&c.TermMonths, &c.CreditType, &c.Status, &c.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewNotFoundError("credit", id)
	}
	if err != nil {
		return nil, fmt.Errorf("getting credit %s: %w", id, err)
	}
	return c, nil
}

// List retrieves a paginated list of all credits and the total count.
func (r *CreditRepo) List(ctx context.Context, limit, offset int) ([]*domain.Credit, int64, error) {
	var total int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM credits`).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting credits: %w", err)
	}

	query := `
		SELECT id, client_id, bank_id, min_payment, max_payment, term_months,
		       credit_type, status, created_at
		FROM credits
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	return r.scanCredits(ctx, query, total, limit, offset)
}

// ListByClientID retrieves credits for a specific client with pagination.
func (r *CreditRepo) ListByClientID(ctx context.Context, clientID uuid.UUID, limit, offset int) ([]*domain.Credit, int64, error) {
	var total int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM credits WHERE client_id = $1`, clientID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting credits for client %s: %w", clientID, err)
	}

	query := `
		SELECT id, client_id, bank_id, min_payment, max_payment, term_months,
		       credit_type, status, created_at
		FROM credits
		WHERE client_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, clientID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("listing credits for client %s: %w", clientID, err)
	}
	defer rows.Close()

	credits, err := r.collectCredits(rows)
	if err != nil {
		return nil, 0, err
	}

	return credits, total, nil
}

// UpdateStatus changes the status of a credit application.
func (r *CreditRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.CreditStatus) error {
	query := `UPDATE credits SET status = $2 WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id, status)
	if err != nil {
		return fmt.Errorf("updating credit status %s: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewNotFoundError("credit", id)
	}
	return nil
}

// ListByStatus retrieves all credits with the given status.
func (r *CreditRepo) ListByStatus(ctx context.Context, status domain.CreditStatus) ([]*domain.Credit, error) {
	query := `
		SELECT id, client_id, bank_id, min_payment, max_payment, term_months,
		       credit_type, status, created_at
		FROM credits WHERE status = $1
		ORDER BY created_at ASC`

	rows, err := r.pool.Query(ctx, query, status)
	if err != nil {
		return nil, fmt.Errorf("listing credits by status %s: %w", status, err)
	}
	defer rows.Close()

	return r.collectCredits(rows)
}

func (r *CreditRepo) scanCredits(ctx context.Context, query string, total int64, args ...interface{}) ([]*domain.Credit, int64, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("querying credits: %w", err)
	}
	defer rows.Close()

	credits, err := r.collectCredits(rows)
	if err != nil {
		return nil, 0, err
	}

	return credits, total, nil
}

func (r *CreditRepo) collectCredits(rows pgx.Rows) ([]*domain.Credit, error) {
	var credits []*domain.Credit
	for rows.Next() {
		c := &domain.Credit{}
		if err := rows.Scan(
			&c.ID, &c.ClientID, &c.BankID, &c.MinPayment, &c.MaxPayment,
			&c.TermMonths, &c.CreditType, &c.Status, &c.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning credit row: %w", err)
		}
		credits = append(credits, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating credit rows: %w", err)
	}
	return credits, nil
}
