package service

import (
	"errors"
	"fmt"
	"todo/internal/auth"
	"todo/internal/config"
	"todo/internal/model"
	"todo/internal/repository"
	"todo/internal/utils"

	"github.com/oklog/ulid/v2"
)

type UserService interface {
	Create(user *model.User) (string, error)
	SignIn(user *model.UserSignIn) (string, error)
}

type userService struct {
	repo   repository.UserRepository
	config config.AuthConfig
}

func NewUserService(r *repository.UserRepository, cfg *config.AuthConfig) UserService {
	return &userService{repo: *r, config: *cfg}

}

func (s *userService) Create(user *model.User) (string, error) {
	hashedPassword, err := utils.HashPassword(user.Password)

	if err != nil {
		fmt.Println("Error occurred while hashing the password")
	}

	existingUser, err := s.repo.GetUser(user.Email)

	if err != nil {
		fmt.Println("Error in occurred while getting user", err, existingUser)
	}

	if existingUser != nil {
		return "", errors.New("User already exists")
	}

	newUser := &model.User{
		UserId:   ulid.Make().String(),
		Email:    user.Email,
		Name:     user.Name,
		Password: hashedPassword,
	}

	if err := s.repo.Create(newUser); err != nil {

		fmt.Println("Error occurred while creating the user in user service", err)
		return "", err

	}

	token, err := auth.GenerateToken(newUser.UserId, s.config.JwtSecret)

	if err != nil {
		fmt.Println("Error occurred while creating the token", err)
		return "", err
	}

	return token, nil

}

func (s *userService) SignIn(user *model.UserSignIn) (string, error) {

	existingUser, err := s.repo.GetUser(user.Email)
	if err != nil || existingUser == nil {
		fmt.Println("Error in occurred while getting user", err)
		return "", errors.New("User not found")
	}

	if isPasswordValid := utils.CheckPasswordHash(user.Password, existingUser.Password); !isPasswordValid {
		return "", errors.New("Invalid password")
	}

	token, err := auth.GenerateToken(existingUser.UserId, s.config.JwtSecret)

	if err != nil {
		return "", err
	}

	return token, nil

}
