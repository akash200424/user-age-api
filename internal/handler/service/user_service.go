package service

import (
	"context"
	"errors"
	"time"

	"user-age-api/internal/logger"
	"user-age-api/internal/repository"

	"go.uber.org/zap"
)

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

func (s *UserService) GetUserByID(
	ctx context.Context,
	id int32,
) (*UserResponse, error) {

	userRow, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !userRow.Dob.Valid {
		return nil, errors.New("invalid dob")
	}

	if !userRow.CreatedAt.Valid {
		return nil, errors.New("invalid created_at")
	}

	age := calculateAge(userRow.Dob.Time)

	// ✅ THIS IS WHERE YOUR LOG BELONGS
	logger.Log.Info("user fetched",
		zap.Int32("user_id", id),
		zap.Int("age", age),
	)

	return &UserResponse{
		ID:        userRow.ID,
		Name:      userRow.Name,
		Dob:       userRow.Dob.Time,
		Age:       age,
		CreatedAt: userRow.CreatedAt.Time,
	}, nil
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

	logger.Log.Info("user created",
		zap.Int32("user_id", userRow.ID),
		zap.String("name", name),
	)

	return &UserResponse{
		ID:        userRow.ID,
		Name:      userRow.Name,
		Dob:       userRow.Dob.Time,
		Age:       age,
		CreatedAt: time.Now(),
	}, nil
}

func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	return age
}
