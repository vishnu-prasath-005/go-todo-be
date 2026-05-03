package service

import (
	"fmt"
	"todo/internal/model"
	"todo/internal/repository"

	"github.com/oklog/ulid/v2"
)

type TaskService interface {
	Create(task *model.Task) error
	Get(page int, limit int) ([]model.Task, error)
	GetById(id ulid.ULID) (*model.Task, error)
	UpdateTask(id string, taskData *model.UpdateTask) error
	DeleteTask(id string) error
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) TaskService {
	return &taskService{repo: *repo}
}

func (s *taskService) Create(task *model.Task) error {
	fmt.Println("In the task service", task)

	if err := s.repo.Save(task); err != nil {
		fmt.Println("Error occurred while executing the query", err)
		return err
	}
	return nil
}

func (s *taskService) Get(page int, limit int) ([]model.Task, error) {
	tasks, err := s.repo.Get(page, limit)

	if err != nil {
		fmt.Println("Error occurred while executing the get query", err)

		return nil, err
	}

	return tasks, nil
}

func (s *taskService) GetById(id ulid.ULID) (*model.Task, error) {
	task, err := s.repo.GetById(id)

	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *taskService) UpdateTask(id string, taskData *model.UpdateTask) error {
	if err := s.repo.UpdateTask(id, taskData); err != nil {
		return err
	}

	return nil
}

func (s *taskService) DeleteTask(id string) error {
	if err := s.repo.DeleteTask(id); err != nil {
		return err
	}

	return nil
}
