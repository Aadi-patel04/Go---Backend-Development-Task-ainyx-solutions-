// internal/repository/user_repository.go

package repository

import (
	"context"
	"time"

	db "github.com/aditya/go-user-api/db/sqlc"
)

// UserRepository defines the interface for all DB operations on users
type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (db.User, error)
	GetByID(ctx context.Context, id int32) (db.User, error)
	Update(ctx context.Context, id int32, name string, dob time.Time) (db.User, error)
	Delete(ctx context.Context, id int32) error
	List(ctx context.Context, limit, offset int32) ([]db.User, error)
}

type userRepository struct {
	q db.Querier
}

// NewUserRepository wires a Querier (SQLC) into the repository
func NewUserRepository(q db.Querier) UserRepository {
	return &userRepository{q: q}
}

func (r *userRepository) Create(ctx context.Context, name string, dob time.Time) (db.User, error) {
	return r.q.CreateUser(ctx, name, dob)
}

func (r *userRepository) GetByID(ctx context.Context, id int32) (db.User, error) {
	return r.q.GetUserByID(ctx, id)
}

func (r *userRepository) Update(ctx context.Context, id int32, name string, dob time.Time) (db.User, error) {
	return r.q.UpdateUser(ctx, name, dob, id)
}

func (r *userRepository) Delete(ctx context.Context, id int32) error {
	return r.q.DeleteUser(ctx, id)
}

func (r *userRepository) List(ctx context.Context, limit, offset int32) ([]db.User, error) {
	return r.q.ListUsers(ctx, limit, offset)
}
