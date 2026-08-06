package service

import (
	"errors"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/ted/family-photos/internal/model"
	"github.com/ted/family-photos/internal/repository"
)

type AlbumService struct {
	albumRepo  *repository.AlbumRepo
	photoRepo  *repository.PhotoRepo
	familyRepo *repository.FamilyRepo
}

func NewAlbumService(albumRepo *repository.AlbumRepo, photoRepo *repository.PhotoRepo, familyRepo *repository.FamilyRepo) *AlbumService {
	return &AlbumService{albumRepo: albumRepo, photoRepo: photoRepo, familyRepo: familyRepo}
}

type CreateAlbumInput struct {
	FamilyID    string  `json:"family_id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	CreatedBy   string  `json:"created_by"`
}

func (s *AlbumService) Create(input CreateAlbumInput) (*model.Album, error) {
	now := time.Now()
	album := &model.Album{
		ID:          ulid.Make().String(),
		FamilyID:    input.FamilyID,
		Name:        input.Name,
		Description: input.Description,
		CreatedBy:   input.CreatedBy,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.albumRepo.Create(album); err != nil {
		return nil, err
	}
	return album, nil
}

func (s *AlbumService) ListAll() ([]model.Album, error) {
	return s.albumRepo.FindAll()
}

func (s *AlbumService) ListByFamily(familyID string) ([]model.Album, error) {
	return s.albumRepo.FindByFamilyID(familyID)
}

func (s *AlbumService) GetByID(id string) (*model.Album, error) {
	return s.albumRepo.FindByID(id)
}

type UpdateAlbumInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (s *AlbumService) Update(id string, input UpdateAlbumInput) (*model.Album, error) {
	album, err := s.albumRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	album.Name = input.Name
	album.Description = input.Description
	if err := s.albumRepo.Update(album); err != nil {
		return nil, err
	}
	return album, nil
}

func (s *AlbumService) Delete(id, userID string) error {
	album, err := s.albumRepo.FindByID(id)
	if err != nil {
		return err
	}
	if album.CreatedBy == userID {
		return s.albumRepo.Delete(id)
	}
	family, err := s.familyRepo.FindByID(album.FamilyID)
	if err == nil && family.CreatedBy == userID {
		return s.albumRepo.Delete(id)
	}
	return errors.New("只有建立者或家庭建立者才能刪除此相簿")
}

func (s *AlbumService) SetCoverPhoto(albumID, photoID string) error {
	return s.albumRepo.UpdateCoverPhoto(albumID, photoID)
}

func (s *AlbumService) AutoSetCover(albumID string) error {
	photo, err := s.photoRepo.FindFirstPhotoByAlbumID(albumID)
	if err != nil {
		return nil
	}
	return s.albumRepo.UpdateCoverPhoto(albumID, photo.ID)
}