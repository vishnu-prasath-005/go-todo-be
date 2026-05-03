package model

import "github.com/oklog/ulid/v2"

type User struct {
	UserId   string `json:"userId,omitempty"`
	Name     string `json:"name" binding:"required,min=2,max=10"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	UserId ulid.ULID `json:"userId,omitempty" binding:"required"`
	Name   string    `json:"name" binding:"required,min=2,max=10"`
	Email  string    `json:"email" binding:"required,email"`
}

type UserSignIn struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
