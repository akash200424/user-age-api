package repository

import (
	"context"
	"time"

	db "user-age-api/db/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	queries *db.Queries
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		queries: db.New(pool),
	}
}

// CreateUser inserts a new user
func (r *UserRepository) CreateUser(
	ctx context.Context,
	name string,
	dob time.Time,
) (db.CreateUserRow, error) {

	return r.queries.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob: pgtype.Date{
			Time:  dob,
			Valid: true,
		},
	})
}

// GetUserByID fetches user by id
func (r *UserRepository) GetUserByID(
	ctx context.Context,
	id int32,
) (db.User, error) {

	return r.queries.GetUserByID(ctx, id)
}
