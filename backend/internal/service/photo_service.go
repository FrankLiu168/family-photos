package service

import (
	"archive/zip"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nfnt/resize"
	"github.com/oklog/ulid/v2"

	"github.com/ted/family-photos/internal/model"
	"github.com/ted/family-photos/internal/repository"
)

type PhotoService struct {
	photoRepo *repository.PhotoRepo
	albumRepo *repository.AlbumRepo
	uploadDir string
}

func NewPhotoService(photoRepo *repository.PhotoRepo, albumRepo *repository.AlbumRepo, uploadDir string) *PhotoService {
	return &PhotoService{photoRepo: photoRepo, albumRepo: albumRepo, uploadDir: uploadDir}
}

type UploadResult struct {
	Photo *model.Photo `json:"photo"`
}

func (s *PhotoService) Upload(albumID, uploaderID string, file io.Reader, originalName, mimeType string, fileSize int64) (*UploadResult, error) {
	ext := strings.ToLower(filepath.Ext(originalName))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".webp" {
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}

	now := time.Now()
	photoID := ulid.Make().String()

	albumDir := filepath.Join(s.uploadDir, albumID)
	thumbDir := filepath.Join(albumDir, "thumbs")
	if err := os.MkdirAll(thumbDir, 0755); err != nil {
		return nil, err
	}

	fileName := photoID + ext
	filePath := filepath.Join(albumDir, fileName)

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return nil, err
	}

	width, height := 0, 0
	thumb200Path := ""
	thumb800Path := ""

	if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
		src, err := os.Open(filePath)
		if err == nil {
			defer src.Close()
			width, height, thumb200Path, thumb800Path = s.generateThumbnails(src, photoID, thumbDir, ext)
		}
	}

	photo := &model.Photo{
		ID:            photoID,
		AlbumID:       albumID,
		UploaderID:    uploaderID,
		OriginalName:  originalName,
		FileName:      fileName,
		MimeType:      mimeType,
		FileSize:      fileSize,
		Width:         width,
		Height:        height,
		Thumb200Path:  thumb200Path,
		Thumb800Path:  thumb800Path,
		CreatedAt:     now,
	}

	if err := s.photoRepo.Create(photo); err != nil {
		return nil, err
	}

	s.albumRepo.UpdateCoverPhoto(albumID, photoID)

	return &UploadResult{Photo: photo}, nil
}

func (s *PhotoService) generateThumbnails(src io.Reader, photoID, thumbDir, ext string) (int, int, string, string) {
	img, format, err := image.Decode(src)
	if err != nil {
		return 0, 0, "", ""
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	thumb200 := filepath.Join(thumbDir, photoID+"_200"+ext)
	thumb800 := filepath.Join(thumbDir, photoID+"_800"+ext)

	saveThumb := func(path string, width uint) {
		thumb := resize.Resize(width, 0, img, resize.Lanczos3)
		f, err := os.Create(path)
		if err != nil {
			return
		}
		defer f.Close()
		if format == "png" {
			png.Encode(f, thumb)
		} else {
			jpeg.Encode(f, thumb, &jpeg.Options{Quality: 85})
		}
	}

	saveThumb(thumb200, 200)
	saveThumb(thumb800, 800)

	return width, height, thumb200, thumb800
}

func (s *PhotoService) ListByAlbum(albumID string) ([]model.Photo, error) {
	return s.photoRepo.FindByAlbumID(albumID)
}

func (s *PhotoService) GetByID(id string) (*model.Photo, error) {
	return s.photoRepo.FindByID(id)
}

func (s *PhotoService) Delete(id string) error {
	photo, err := s.photoRepo.FindByID(id)
	if err != nil {
		return err
	}

	os.Remove(filepath.Join(s.uploadDir, photo.AlbumID, photo.FileName))
	os.Remove(photo.Thumb200Path)
	os.Remove(photo.Thumb800Path)

	return s.photoRepo.Delete(id)
}

func (s *PhotoService) GetFilePath(photo *model.Photo) string {
	return filepath.Join(s.uploadDir, photo.AlbumID, photo.FileName)
}

func (s *PhotoService) ZipAlbum(albumID string, w io.Writer) error {
	photos, err := s.photoRepo.FindByAlbumID(albumID)
	if err != nil {
		return err
	}

	zw := zip.NewWriter(w)
	defer zw.Close()

	for _, p := range photos {
		f, err := os.Open(filepath.Join(s.uploadDir, p.AlbumID, p.FileName))
		if err != nil {
			continue
		}

		zf, err := zw.Create(p.OriginalName)
		if err != nil {
			f.Close()
			return err
		}

		io.Copy(zf, f)
		f.Close()
	}

	return nil
}