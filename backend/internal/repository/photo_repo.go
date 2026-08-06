package repository

import (
	"gorm.io/gorm"

	"github.com/ted/family-photos/internal/model"
)

type PhotoRepo struct {
	db *gorm.DB
}

func NewPhotoRepo(db *gorm.DB) *PhotoRepo {
	return &PhotoRepo{db: db}
}

func (r *PhotoRepo) Create(photo *model.Photo) error {
	return r.db.Create(photo).Error
}

func (r *PhotoRepo) FindByAlbumID(albumID string) ([]model.Photo, error) {
	var photos []model.Photo
	err := r.db.Where("album_id = ?", albumID).Order("created_at ASC").Find(&photos).Error
	return photos, err
}

func (r *PhotoRepo) FindByID(id string) (*model.Photo, error) {
	var p model.Photo
	err := r.db.Where("id = ?", id).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PhotoRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Photo{}).Error
}

func (r *PhotoRepo) DeleteByAlbumID(albumID string) error {
	return r.db.Where("album_id = ?", albumID).Delete(&model.Photo{}).Error
}

func (r *PhotoRepo) CountByAlbumID(albumID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Photo{}).Where("album_id = ?", albumID).Count(&count).Error
	return count, err
}

func (r *PhotoRepo) FindFirstPhotoByAlbumID(albumID string) (*model.Photo, error) {
	var p model.Photo
	err := r.db.Where("album_id = ?", albumID).Order("created_at ASC").First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PhotoRepo) FindByIDs(ids []string) ([]model.Photo, error) {
	var photos []model.Photo
	err := r.db.Where("id IN ?", ids).Find(&photos).Error
	return photos, err
}