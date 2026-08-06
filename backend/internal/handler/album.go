package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ted/family-photos/internal/middleware"
	"github.com/ted/family-photos/internal/service"
	"github.com/ted/family-photos/internal/storage"
)

type AlbumHandler struct {
	albumService *service.AlbumService
	storage      *storage.LocalStorage
}

func NewAlbumHandler(albumService *service.AlbumService, storage *storage.LocalStorage) *AlbumHandler {
	return &AlbumHandler{albumService: albumService, storage: storage}
}

type CreateAlbumRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description"`
}

func (h *AlbumHandler) ListPublic(c *gin.Context) {
	albums, err := h.albumService.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, albums)
}

func (h *AlbumHandler) List(c *gin.Context) {
	familyID := middleware.GetFamilyID(c)
	if familyID == "" {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}
	albums, err := h.albumService.ListByFamily(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, albums)
}

func (h *AlbumHandler) Create(c *gin.Context) {
	familyID := middleware.GetFamilyID(c)
	userID := middleware.GetUserID(c)
	if familyID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "請先加入或建立一個家庭"})
		return
	}
	var req CreateAlbumRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	album, err := h.albumService.Create(service.CreateAlbumInput{
		FamilyID:    familyID,
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, album)
}

func (h *AlbumHandler) Get(c *gin.Context) {
	id := c.Param("id")
	album, err := h.albumService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "album not found"})
		return
	}
	c.JSON(http.StatusOK, album)
}

func (h *AlbumHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req service.UpdateAlbumInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	album, err := h.albumService.Update(id, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, album)
}

func (h *AlbumHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	userID := middleware.GetUserID(c)
	if err := h.albumService.Delete(id, userID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "album deleted"})
}