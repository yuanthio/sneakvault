package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// TokenVersionReader adapts UserRepository to the JWT middleware contract.
type TokenVersionReader struct {
	users UserRepository
}

func NewTokenVersionReader(users UserRepository) *TokenVersionReader {
	return &TokenVersionReader{users: users}
}

func (r *TokenVersionReader) CurrentTokenVersion(ctx context.Context, userID string) (int, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return 0, fmt.Errorf("invalid user id")
	}
	user, err := r.users.FindByID(ctx, id)
	if err != nil {
		return 0, err
	}
	return user.TokenVersion, nil
}
