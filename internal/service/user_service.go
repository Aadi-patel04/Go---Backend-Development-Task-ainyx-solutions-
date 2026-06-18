// internal/service/user_service.go

package service

import (
	"context"
	"errors"
	"time"

	db "github.com/aditya/go-user-api/db/sqlc"
	"github.com/aditya/go-user-api/internal/models"
	"github.com/aditya/go-user-api/internal/repository"
)

// ErrNotFound is returned when a user does not exist
var ErrNotFound = errors.New("user not found")

// UserService defines all business logic operations
type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUser(ctx context.Context, id int32) (models.UserDetailResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
	ListUsers(ctx context.Context, limit, offset int32) ([]models.UserDetailResponse, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// ── Age Calculation ───────────────────────────────────────────────────────────
// CalculateAge uses Go's time package to compute age from dob to today.
// It subtracts 1 if the birthday hasn't occurred yet this calendar year.
func CalculateAge(dob time.Time) int {
	now := time.Now()
	years := now.Year() - dob.Year()

	// Check if birthday has already passed this year
	birthdayThisYear := time.Date(now.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, now.Location())
	if now.Before(birthdayThisYear) {
		years--
	}
	return years
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

func toUserResponse(u db.User) models.UserResponse {
	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		Dob:  formatDate(u.Dob),
	}
}

func toUserDetailResponse(u db.User) models.UserDetailResponse {
	return models.UserDetailResponse{
		ID:   u.ID,
		Name: u.Name,
		Dob:  formatDate(u.Dob),
		Age:  CalculateAge(u.Dob),
	}
}

// ── Service Methods ───────────────────────────────────────────────────────────

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}
	user, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}
	return toUserResponse(user), nil
}

func (s *userService) GetUser(ctx context.Context, id int32) (models.UserDetailResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, db.ErrNoRows) {
			return models.UserDetailResponse{}, ErrNotFound
		}
		return models.UserDetailResponse{}, err
	}
	return toUserDetailResponse(user), nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}
	user, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		if errors.Is(err, db.ErrNoRows) {
			return models.UserResponse{}, ErrNotFound
		}
		return models.UserResponse{}, err
	}
	return toUserResponse(user), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, db.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *userService) ListUsers(ctx context.Context, limit, offset int32) ([]models.UserDetailResponse, error) {
	users, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	result := make([]models.UserDetailResponse, len(users))
	for i, u := range users {
		result[i] = toUserDetailResponse(u)
	}
	return result, nil
}
