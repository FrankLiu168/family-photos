package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ted/family-photos/internal/middleware"
	"github.com/ted/family-photos/internal/service"
)

type PhotoHandler struct {
	photoService *service.PhotoService
	albumService *service.AlbumService
}

func NewPhotoHandler(photoService *service.PhotoService, albumService *service.AlbumService) *PhotoHandler {
	return &PhotoHandler{photoService: photoService, albumService: albumService}
}

func (h *PhotoHandler) Upload(c *gin.Context) {
	albumID := c.Param("id")
	userID := middleware.GetUserID(c)

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid multipart form"})
		return
	}

	files := form.File["photos"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no photos provided"})
		return
	}

	var results []*service.UploadResult
	var errors []string

	for _, f := range files {
		file, err := f.Open()
		if err != nil {
			errors = append(errors, f.Filename+": "+err.Error())
			continue
		}

		result, err := h.photoService.Upload(albumID, userID, file, f.Filename, f.Header.Get("Content-Type"), f.Size)
		file.Close()
		if err != nil {
			errors = append(errors, f.Filename+": "+err.Error())
			continue
		}
		results = append(results, result)
	}

	c.JSON(http.StatusCreated, gin.H{
		"uploaded": results,
		"errors":   errors,
	})
}

func (h *PhotoHandler) List(c *gin.Context) {
	albumID := c.Param("id")
	photos, err := h.photoService.ListByAlbum(albumID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, photos)
}

func (h *PhotoHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.photoService.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "photo deleted"})
}

func (h *PhotoHandler) Download(c *gin.Context) {
	id := c.Param("id")
	photo, err := h.photoService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "photo not found"})
		return
	}
	c.FileAttachment(h.photoService.GetFilePath(photo), photo.OriginalName)
}

func (h *PhotoHandler) Thumbnail(c *gin.Context) {
	id := c.Param("id")
	sizeStr := c.DefaultQuery("size", "200")

	photo, err := h.photoService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "photo not found"})
		return
	}

	thumbPath := photo.Thumb200Path
	if sizeStr == "800" {
		thumbPath = photo.Thumb800Path
	}

	if thumbPath == "" {
		c.File(h.photoService.GetFilePath(photo))
		return
	}
	c.File(thumbPath)
}

func (h *PhotoHandler) ZipDownload(c *gin.Context) {
	albumID := c.Param("id")
	c.Writer.Header().Set("Content-Type", "application/zip")
	c.Writer.Header().Set("Content-Disposition", `attachment; filename="`+albumID+`.zip"`)
	if err := h.photoService.ZipAlbum(albumID, c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

func (h *PhotoHandler) SetCover(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		PhotoID string `json:"photo_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.albumService.SetCoverPhoto(id, req.PhotoID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "cover updated"})
}