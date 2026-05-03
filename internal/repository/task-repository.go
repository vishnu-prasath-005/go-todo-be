package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
	"todo/internal/model"

	"github.com/oklog/ulid/v2"
)

type TaskRepository interface {
	Save(task *model.Task) error
	Get(page int, limit int) ([]model.Task, error)
	GetById(id ulid.ULID) (*model.Task, error)
	UpdateTask(id string, task *model.UpdateTask) error
	DeleteTask(id string) error
}

type taskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (repo *taskRepository) Save(task *model.Task) error {
	query := `INSERT INTO tasks (id,title,description,status,created_at,updated_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := repo.db.Exec(query, ulid.Make().String(), task.Title, task.Description, model.StatusPending, time.Now(), time.Now())

	return err
}

func (repo *taskRepository) Get(page int, limit int) ([]model.Task, error) {
	query := `SELECT id, title, description, status, created_at, updated_at FROM tasks LIMIT $1 OFFSET $2`

	rows, err := repo.db.Query(query, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []model.Task

	for rows.Next() {
		var task model.Task

		err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (repo *taskRepository) GetById(id ulid.ULID) (*model.Task, error) {
	query := `SELECT * FROM tasks WHERE id = $1`
	var task model.Task
	err := repo.db.QueryRow(query, id.String()).Scan(&task.ID, &task.Title,
		&task.Description,
		&task.Status,
		&task.CreatedAt,
		&task.UpdatedAt)

	if err != nil {
		fmt.Print("Error occurred while getting one row", err.Error())
		return nil, err
	}
	return &task, nil
}

func (repo *taskRepository) UpdateTask(id string, req *model.UpdateTask) error {

	if req.Title == nil && req.Description == nil && req.Status == nil {
		return nil
	}

	var queryParts []string
	var args []interface{}
	argID := 1

	if req.Title != nil {
		queryParts = append(queryParts, fmt.Sprintf("title = $%d", argID))
		args = append(args, *req.Title)
		argID++
	}

	if req.Description != nil {
		queryParts = append(queryParts, fmt.Sprintf("description = $%d", argID))
		args = append(args, *req.Description)
		argID++
	}

	if req.Status != nil {
		queryParts = append(queryParts, fmt.Sprintf("status = $%d", argID))
		args = append(args, *req.Status)
		argID++
	}

	queryParts = append(queryParts, "updated_at = CURRENT_TIMESTAMP")

	baseQuery := "UPDATE tasks SET " + strings.Join(queryParts, ", ")
	baseQuery += fmt.Sprintf(" WHERE id = $%d", argID)
	args = append(args, id)

	result, err := repo.db.Exec(baseQuery, args...)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (repo *taskRepository) DeleteTask(id string) error {
	query := `DELETE FROM tasks WHERE id = $1;`

	result, err := repo.db.Exec(query, id)

	if err != nil {
		return err
	}
	rowsAffected, error := result.RowsAffected()

	if error != nil {
		return error
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
