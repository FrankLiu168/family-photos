package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ted/family-photos/internal/middleware"
	"github.com/ted/family-photos/internal/service"
)

type FamilyHandler struct {
	familyService *service.FamilyService
	authService   *service.AuthService
}

func NewFamilyHandler(familyService *service.FamilyService, authService *service.AuthService) *FamilyHandler {
	return &FamilyHandler{familyService: familyService, authService: authService}
}

type CreateFamilyRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *FamilyHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req CreateFamilyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	family, familyID, err := h.familyService.Create(req.Name, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	newToken, _ := h.authService.GenerateToken(userID, familyID)

	c.JSON(http.StatusCreated, gin.H{
		"family": family,
		"token":  newToken,
	})
}

type JoinWithUserRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
}

func (h *FamilyHandler) JoinWithUser(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req JoinWithUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	family, familyID, err := h.familyService.JoinWithUser(userID, req.InviteCode)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newToken, _ := h.authService.GenerateToken(userID, familyID)

	c.JSON(http.StatusOK, gin.H{
		"family": family,
		"token":  newToken,
	})
}

type JoinRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
	FamilyID   string `json:"family_id" binding:"required"`
	Name       string `json:"name" binding:"required"`
	Email      string `json:"email" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

func (h *FamilyHandler) Join(c *gin.Context) {
	var req JoinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.familyService.Join(req.FamilyID, req.InviteCode, req.Name, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, _, err := h.authService.Login(service.LoginInput{Email: req.Email, Password: req.Password})
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{"user": user})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": user, "token": token})
}

func (h *FamilyHandler) Members(c *gin.Context) {
	familyID := middleware.GetFamilyID(c)
	members, err := h.familyService.GetMembers(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, members)
}

func (h *FamilyHandler) RemoveMember(c *gin.Context) {
	familyID := middleware.GetFamilyID(c)
	userID := c.Param("id")
	requesterID := middleware.GetUserID(c)
	if err := h.familyService.RemoveMember(familyID, userID, requesterID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "member removed"})
}

func (h *FamilyHandler) RegenerateInviteCode(c *gin.Context) {
	familyID := middleware.GetFamilyID(c)
	code, err := h.familyService.RegenerateInviteCode(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"invite_code": code})
}

func (h *FamilyHandler) GetFamily(c *gin.Context) {
	familyID := middleware.GetFamilyID(c)
	if familyID == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "no family"})
		return
	}
	family, err := h.familyService.GetFamily(familyID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, family)
}

type LeaveRequest struct {
	TransferTo *string `json:"transfer_to"`
}

func (h *FamilyHandler) Leave(c *gin.Context) {
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)
	if familyID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "沒有家庭可退出"})
		return
	}

	newOwner, err := h.familyService.Leave(familyID, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, _ := h.authService.GetUserByID(userID)
	newToken, _ := h.authService.GenerateToken(userID, "")

	resp := gin.H{
		"message": "已退出家庭",
		"token":   newToken,
		"user":    user,
	}
	if newOwner != "" {
		resp["new_owner_id"] = newOwner
	}

	c.JSON(http.StatusOK, resp)
}

func (h *FamilyHandler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)
	if familyID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "沒有家庭可刪除"})
		return
	}

	if err := h.familyService.Delete(familyID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newToken, _ := h.authService.GenerateToken(userID, "")
	c.JSON(http.StatusOK, gin.H{
		"message": "已刪除家庭",
		"token":   newToken,
	})
}