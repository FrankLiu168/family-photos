package repository

import (
	"gorm.io/gorm"

	"github.com/ted/family-photos/internal/model"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepo) UpdateFamilyID(userID, familyID string) error {
	if familyID == "" {
		return r.db.Model(&model.User{}).Where("id = ?", userID).Update("family_id", nil).Error
	}
	return r.db.Model(&model.User{}).Where("id = ?", userID).Update("family_id", familyID).Error
}

func (r *UserRepo) FindByEmail(email string) (*model.User, error) {
	var u model.User
	err := r.db.Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) FindByID(id string) (*model.User, error) {
	var u model.User
	err := r.db.Where("id = ?", id).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) FindByFamilyID(familyID string) ([]model.User, error) {
	var users []model.User
	err := r.db.Where("family_id = ?", familyID).Order("created_at ASC").Find(&users).Error
	return users, err
}

func (r *UserRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.User{}).Error
}

func (r *UserRepo) CountByFamilyID(familyID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.User{}).Where("family_id = ?", familyID).Count(&count).Error
	return count, err
}