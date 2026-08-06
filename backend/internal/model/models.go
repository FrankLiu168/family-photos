package model

import "time"

type Family struct {
	ID         string    `gorm:"primaryKey;size:26" json:"id"`
	Name       string    `gorm:"size:100;not null" json:"name"`
	InviteCode string    `gorm:"uniqueIndex;size:20;not null" json:"invite_code"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	CreatedBy  string    `gorm:"size:26;not null" json:"created_by"`
}

func (Family) TableName() string { return "families" }

type User struct {
	ID           string    `gorm:"primaryKey;size:26" json:"id"`
	FamilyID     *string   `gorm:"size:26;index" json:"family_id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Email        string    `gorm:"uniqueIndex;size:255;not null" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (User) TableName() string { return "users" }

type Album struct {
	ID            string     `gorm:"primaryKey;size:26" json:"id"`
	FamilyID      string     `gorm:"size:26;index;not null" json:"family_id"`
	Name          string     `gorm:"size:200;not null" json:"name"`
	Description   *string    `gorm:"type:text" json:"description"`
	CoverPhotoID  *string    `gorm:"size:26" json:"cover_photo_id"`
	CreatedBy     string     `gorm:"size:26;not null" json:"created_by"`
	CreatedAt     time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	FamilyName    string     `json:"family_name"`
}

func (Album) TableName() string { return "albums" }

type Photo struct {
	ID            string    `gorm:"primaryKey;size:26" json:"id"`
	AlbumID       string    `gorm:"size:26;index;not null" json:"album_id"`
	UploaderID    string    `gorm:"size:26;index;not null" json:"uploader_id"`
	OriginalName  string    `gorm:"size:255;not null" json:"original_name"`
	FileName      string    `gorm:"size:255;not null" json:"file_name"`
	MimeType      string    `gorm:"size:50;not null" json:"mime_type"`
	FileSize      int64     `gorm:"not null" json:"file_size"`
	Width         int       `gorm:"default:0" json:"width"`
	Height        int       `gorm:"default:0" json:"height"`
	Thumb200Path  string    `gorm:"column:thumb_200_path;size:255" json:"thumb_200_path"`
	Thumb800Path  string    `gorm:"column:thumb_800_path;size:255" json:"thumb_800_path"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Photo) TableName() string { return "photos" }

