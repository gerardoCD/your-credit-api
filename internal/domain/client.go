package domain

import (
	"regexp"
	"time"

	"github.com/google/uuid"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Client represents a person applying for credit.
type Client struct {
	ID        uuid.UUID `json:"id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	BirthDate time.Time `json:"birth_date"`
	Country   string    `json:"country"`
	CreatedAt time.Time `json:"created_at"`
}

// Validate checks that all required fields are present and valid.
func (c *Client) Validate() error {
	fields := make(map[string]string)

	if c.FullName == "" {
		fields["full_name"] = "full name is required"
	}
	if c.Email == "" {
		fields["email"] = "email is required"
	} else if !emailRegex.MatchString(c.Email) {
		fields["email"] = "email format is invalid"
	}
	if c.BirthDate.IsZero() {
		fields["birth_date"] = "birth date is required"
	} else if c.Age() < 18 {
		fields["birth_date"] = "client must be at least 18 years old"
	}
	if c.Country == "" {
		fields["country"] = "country is required"
	}

	if len(fields) > 0 {
		return NewValidationError("invalid client data", fields)
	}
	return nil
}

// Age returns the client's age in years based on their birth date.
func (c *Client) Age() int {
	now := time.Now()
	age := now.Year() - c.BirthDate.Year()
	if now.YearDay() < c.BirthDate.YearDay() {
		age--
	}
	return age
}
