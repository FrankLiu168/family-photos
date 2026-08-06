package repository

import (
	"gorm.io/gorm"

	"github.com/ted/family-photos/internal/model"
)

type FamilyRepo struct {
	db *gorm.DB
}

func NewFamilyRepo(db *gorm.DB) *FamilyRepo {
	return &FamilyRepo{db: db}
}

func (r *FamilyRepo) Create(family *model.Family) error {
	return r.db.Create(family).Error
}

func (r *FamilyRepo) FindByID(id string) (*model.Family, error) {
	var f model.Family
	err := r.db.Where("id = ?", id).First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FamilyRepo) FindByInviteCode(code string) (*model.Family, error) {
	var f model.Family
	err := r.db.Where("invite_code = ?", code).First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FamilyRepo) UpdateInviteCode(id, code string) error {
	return r.db.Model(&model.Family{}).Where("id = ?", id).Update("invite_code", code).Error
}

func (r *FamilyRepo) UpdateCreatedBy(id, userID string) error {
	return r.db.Model(&model.Family{}).Where("id = ?", id).Update("created_by", userID).Error
}

func (r *FamilyRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Family{}).Error
}