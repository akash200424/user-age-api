package service

import (
	"context"
	"errors"
	"time"

	"user-age-api/internal/repository"
)

// UserResponse is what API will return
type UserResponse struct {
	ID        int32     `json:"id"`
	Name      string    `json:"name"`
	Dob       time.Time `json:"dob"`
	Age       int       `json:"age"`
	CreatedAt time.Time `json:"created_at"`
}

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// GetUserByID returns user with calculated age
func (s *UserService) GetUserByID(
	ctx context.Context,
	id int32,
) (*UserResponse, error) {

	userRow, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !userRow.Dob.Valid {
		return nil, errors.New("invalid date of birth")
	}

	age := calculateAge(userRow.Dob.Time)

	return &UserResponse{
		ID:        userRow.ID,
		Name:      userRow.Name,
		Dob:       userRow.Dob.Time,
		Age:       age,
		CreatedAt: userRow.CreatedAt.Time}, nil
}
func (s *UserService) CreateUser(
	ctx context.Context,
	name string,
	dob time.Time,
) (*UserResponse, error) {

	userRow, err := s.repo.CreateUser(ctx, name, dob)
	if err != nil {
		return nil, err
	}

	age := calculateAge(dob)

	return &UserResponse{
		ID:        userRow.ID,
		Name:      userRow.Name,
		Dob:       userRow.Dob.Time,
		Age:       age,
		CreatedAt: time.Now(), // created_at not returned by CreateUser
	}, nil
}

// calculateAge computes age from DOB
func calculateAge(dob time.Time) int {
	now := time.Now()

	age := now.Year() - dob.Year()

	// Adjust if birthday hasn’t occurred yet this year
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	return age
}
