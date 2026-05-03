package repository

import (
	"database/sql"
	"fmt"
	"todo/internal/model"

	"github.com/oklog/ulid/v2"
)

type UserRepository interface {
	Create(user *model.User) error
	GetUser(email string) (*model.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *model.User) error {
	query := `INSERT INTO users (userId, name, email, password) VALUES ($1, $2, $3, $4)`

	if _, err := r.db.Exec(query, ulid.Make().String(), user.Name, user.Email, user.Password); err != nil {
		fmt.Print("Error while creating the user", err)
		return err
	}

	return nil
}

func (r *userRepository) GetUser(email string) (*model.User, error) {
	query := `SELECT * FROM users WHERE email= $1`
	user := model.User{}
	err := r.db.QueryRow(query, email).Scan(&user.UserId, &user.Email, &user.Name, &user.Password)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
