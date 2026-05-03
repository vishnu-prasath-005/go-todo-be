package handler

import (
	"fmt"
	"net/http"
	"time"
	"todo/internal/model"
	"todo/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{service: *s}
}

func (h *UserHandler) CreateUser(ctx *gin.Context) {
	user := model.User{}

	if err := ctx.ShouldBindBodyWithJSON(&user); err != nil {
		fmt.Println("In valid body params", err)

		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return
	}

	token, err := h.service.Create(&user)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.SetSameSite(http.SameSiteStrictMode)

	ctx.SetCookie(
		"auth_token",                    // Name of the cookie
		token,                           // The actual JWT or session token
		int(24*time.Hour/1/time.Second), // MaxAge in seconds (e.g., 24 hours)
		"/",                             // Path (available to the entire domain)
		"localhost",                     // Domain (use your real domain in production, e.g., "example.com")
		true,                            // Secure (true = only send over HTTPS)
		true,                            // HttpOnly (true = inaccessible to JavaScript/XSS)
	)

	ctx.JSON(http.StatusAccepted, gin.H{"token": token})

}

func (h *UserHandler) SignIn(ctx *gin.Context) {
	signInData := model.UserSignIn{}

	if err := ctx.ShouldBindBodyWithJSON(&signInData); err != nil {
		fmt.Println("In valid body params", err)

		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return
	}

	token, err := h.service.SignIn(&signInData)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.SetSameSite(http.SameSiteStrictMode)

	ctx.SetCookie(
		"auth_token",                    // Name of the cookie
		token,                           // The actual JWT or session token
		int(24*time.Hour/1/time.Second), // MaxAge in seconds (e.g., 24 hours)
		"/",                             // Path (available to the entire domain)
		"localhost",                     // Domain (use your real domain in production, e.g., "example.com")
		true,                            // Secure (true = only send over HTTPS)
		true,                            // HttpOnly (true = inaccessible to JavaScript/XSS)
	)

	ctx.JSON(http.StatusOK, gin.H{"token": token})

}
