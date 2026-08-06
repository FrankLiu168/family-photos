package repository

import (
	"gorm.io/gorm"

	"github.com/ted/family-photos/internal/model"
)

type AlbumRepo struct {
	db *gorm.DB
}

func NewAlbumRepo(db *gorm.DB) *AlbumRepo {
	return &AlbumRepo{db: db}
}

func (r *AlbumRepo) Create(album *model.Album) error {
	return r.db.Select("ID", "FamilyID", "Name", "Description", "CoverPhotoID", "CreatedBy", "CreatedAt", "UpdatedAt").Create(album).Error
}

func (r *AlbumRepo) FindAll() ([]model.Album, error) {
	var albums []model.Album
	err := r.db.Raw("SELECT a.*, COALESCE(f.name,'') AS family_name FROM albums a JOIN families f ON f.id = a.family_id ORDER BY a.updated_at DESC").Scan(&albums).Error
	return albums, err
}

func (r *AlbumRepo) FindByFamilyID(familyID string) ([]model.Album, error) {
	var albums []model.Album
	err := r.db.Select("ID", "FamilyID", "Name", "Description", "CoverPhotoID", "CreatedBy", "CreatedAt", "UpdatedAt").Where("family_id = ?", familyID).Order("updated_at DESC").Find(&albums).Error
	return albums, err
}

func (r *AlbumRepo) FindByID(id string) (*model.Album, error) {
	var a model.Album
	err := r.db.Select("ID", "FamilyID", "Name", "Description", "CoverPhotoID", "CreatedBy", "CreatedAt", "UpdatedAt").Where("id = ?", id).First(&a).Error
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AlbumRepo) Update(album *model.Album) error {
	return r.db.Model(album).Updates(map[string]interface{}{
		"name":           album.Name,
		"description":    album.Description,
		"cover_photo_id": album.CoverPhotoID,
	}).Error
}

func (r *AlbumRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Album{}).Error
}

func (r *AlbumRepo) UpdateCoverPhoto(albumID, photoID string) error {
	return r.db.Model(&model.Album{}).Where("id = ?", albumID).Update("cover_photo_id", photoID).Error
}