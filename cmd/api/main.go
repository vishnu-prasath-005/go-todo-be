package main

import (
	"fmt"
	"log"
	"todo/internal/config"
	"todo/internal/handler"
	"todo/internal/middleware"
	"todo/internal/repository"
	"todo/internal/service"
	"todo/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	ginCtx := gin.Default()
	cfg := config.LoadConfig()

	db, err := database.NewPostgresConnection(&cfg.Db)

	if err != nil {
		return
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Database connection failed! Wrong credentials or DB is down: %v", err)
	}

	fmt.Println("Db connection succeeded")

	defer db.Close()

	taskRepo := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(&taskRepo)
	taskHandler := handler.NewTaskHandler(&taskService)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(&userRepo, &cfg.Auth)
	userHandler := handler.NewUserHandler(&userService)

	routeTask := ginCtx.Group("/api/tasks")
	routeTask.Use(middleware.AuthMiddleware(cfg.Auth.JwtSecret))
	{
		routeTask.POST("", taskHandler.CreateTask)
		routeTask.GET("", taskHandler.GetAllTask)
		routeTask.GET("/:id", taskHandler.GetById)
		routeTask.PATCH("/:id", taskHandler.UpdateTask)
		routeTask.DELETE("/:id", taskHandler.DeleteTask)
	}

	routeUser := ginCtx.Group("/api/users")
	{
		routeUser.POST("signup", userHandler.CreateUser)
		routeUser.POST("signin", userHandler.SignIn)

	}

	ginCtx.Run(":3000")

}
