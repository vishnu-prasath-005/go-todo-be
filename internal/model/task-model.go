package model

import (
	"time"

	"github.com/oklog/ulid/v2"
)

type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusCompleted  TaskStatus = "completed"
	StatusOnprogress TaskStatus = "onprogress"
)

type Task struct {
	ID          ulid.ULID  `json:"id,omitempty"`
	Title       string     `json:"title" binding:"required,min=3,max=20"`
	Description string     `json:"description" binding:"required,min=3,max=30"`
	Status      TaskStatus `json:"status,omitempty" binding:"omitempty,oneof=pending onprogress completed"`
	CreatedAt   *time.Time `json:"created_at,omitempty"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}
