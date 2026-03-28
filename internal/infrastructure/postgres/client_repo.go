// Package postgres provides PostgreSQL implementations of domain repository interfaces.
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

// ClientRepo implements domain.ClientRepository using PostgreSQL.
type ClientRepo struct {
	pool *pgxpool.Pool
}

// NewClientRepo creates a new PostgreSQL-backed client repository.
func NewClientRepo(pool *pgxpool.Pool) *ClientRepo {
	return &ClientRepo{pool: pool}
}

// Create inserts a new client into the database.
func (r *ClientRepo) Create(ctx context.Context, c *domain.Client) error {
	c.ID = uuid.New()
	query := `
		INSERT INTO clients (id, full_name, email, birth_date, country)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at`

	err := r.pool.QueryRow(ctx, query,
		c.ID, c.FullName, c.Email, c.BirthDate, c.Country,
	).Scan(&c.CreatedAt)
	if err != nil {
		if isDuplicateKey(err) {
			return domain.NewConflictError("a client with this email already exists")
		}
		return fmt.Errorf("creating client: %w", err)
	}
	return nil
}

// GetByID retrieves a client by their UUID.
func (r *ClientRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Client, error) {
	query := `
		SELECT id, full_name, email, birth_date, country, created_at
		FROM clients WHERE id = $1`

	c := &domain.Client{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.FullName, &c.Email, &c.BirthDate, &c.Country, &c.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewNotFoundError("client", id)
	}
	if err != nil {
		return nil, fmt.Errorf("getting client %s: %w", id, err)
	}
	return c, nil
}

// List retrieves a paginated list of clients and the total count.
func (r *ClientRepo) List(ctx context.Context, limit, offset int) ([]*domain.Client, int64, error) {
	var total int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM clients`).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting clients: %w", err)
	}

	query := `
		SELECT id, full_name, email, birth_date, country, created_at
		FROM clients
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("listing clients: %w", err)
	}
	defer rows.Close()

	var clients []*domain.Client
	for rows.Next() {
		c := &domain.Client{}
		if err := rows.Scan(&c.ID, &c.FullName, &c.Email, &c.BirthDate, &c.Country, &c.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scanning client row: %w", err)
		}
		clients = append(clients, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating client rows: %w", err)
	}

	return clients, total, nil
}

// Update modifies an existing client's data.
func (r *ClientRepo) Update(ctx context.Context, c *domain.Client) error {
	query := `
		UPDATE clients
		SET full_name = $2, email = $3, birth_date = $4, country = $5
		WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query,
		c.ID, c.FullName, c.Email, c.BirthDate, c.Country,
	)
	if err != nil {
		if isDuplicateKey(err) {
			return domain.NewConflictError("a client with this email already exists")
		}
		return fmt.Errorf("updating client %s: %w", c.ID, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewNotFoundError("client", c.ID)
	}
	return nil
}

// Delete removes a client by their UUID.
func (r *ClientRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM clients WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("deleting client %s: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewNotFoundError("client", id)
	}
	return nil
}
