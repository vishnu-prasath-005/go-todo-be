package handler

import (
	"fmt"
	"net/http"
	"todo/internal/model"
	"todo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"
)

type TaskHandler struct {
	taskService service.TaskService
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {

	return &TaskHandler{taskService: *service}

}

func (handler *TaskHandler) CreateTask(ctx *gin.Context) {
	var task *model.Task

	if err := ctx.ShouldBindBodyWithJSON(&task); err != nil {
		fmt.Println("Error occurred while parsing")
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return
	}

	if err := handler.taskService.Create(task); err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"message": "Failed to create task", "error": err.Error()})
		return
	}
	ctx.JSON(http.StatusAccepted, gin.H{"message": "Task created"})
}

func (h *TaskHandler) GetAllTask(ctx *gin.Context) {

	pagination := model.Pagination{
		Page:  1,
		Limit: 10,
	}

	if err := ctx.ShouldBindQuery(&pagination); err != nil {
		fmt.Printf("Error occurred while parsing the query")
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Error", "error": err.Error()})
		return
	}

	tasks, err := h.taskService.Get(pagination.Page, pagination.Limit)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Error occurred while getting data", "error": err.Error()})
		return
	}

	ctx.JSON(http.StatusAccepted, gin.H{"message": "Task list", "data": tasks})

}

func (h *TaskHandler) GetById(ctx *gin.Context) {
	idStr := ctx.Param("id")
	if idStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID query parameter is required"})
		return
	}

	id, err := ulid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ULID format"})
		return
	}

	task, err := h.taskService.GetById(id)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Error occurred while getting data", "error": err.Error()})
		return
	}

	ctx.JSON(http.StatusAccepted, gin.H{"message": "Task", "data": task})

}

func (h *TaskHandler) UpdateTask(ctx *gin.Context) {

	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID query parameter is required"})
		return
	}

	var taskData model.UpdateTask

	if err := ctx.ShouldBindBodyWithJSON(&taskData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.taskService.UpdateTask(id, &taskData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusAccepted, gin.H{"message": "Task updated"})

}

func (h *TaskHandler) DeleteTask(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID query parameter is required"})
		return
	}

	if err := h.taskService.DeleteTask(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusAccepted, gin.H{"message": "Task deleted"})

}
