package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ted/family-photos/internal/middleware"
	"github.com/ted/family-photos/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": friendlyError(err, "姓名", "Email", "密碼")})
		return
	}

	result, err := h.authService.Register(service.RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "此 Email 已被註冊"})
		return
	}

	c.JSON(http.StatusCreated, result)
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": friendlyError(err, "Email", "密碼")})
		return
	}

	token, user, err := h.authService.Login(service.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email 或密碼錯誤"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user,
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func friendlyError(err error, _ ...string) string {
	msg := err.Error()
	if strings.Contains(msg, "Email") && strings.Contains(msg, "format") {
		return "Email 格式不正確"
	}
	if strings.Contains(msg, "Email") && strings.Contains(msg, "required") {
		return "請填寫 Email"
	}
	if strings.Contains(msg, "Password") && strings.Contains(msg, "required") {
		return "請填寫 密碼"
	}
	if strings.Contains(msg, "Name") && strings.Contains(msg, "required") {
		return "請填寫 姓名"
	}
	return "請正確填寫所有欄位"
}