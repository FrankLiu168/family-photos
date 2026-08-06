package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/oklog/ulid/v2"
	"github.com/ted/family-photos/internal/model"
	"github.com/ted/family-photos/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo   *repository.UserRepo
	familyRepo *repository.FamilyRepo
	jwtSecret  string
}

func NewAuthService(userRepo *repository.UserRepo, familyRepo *repository.FamilyRepo, jwtSecret string) *AuthService {
	return &AuthService{userRepo: userRepo, familyRepo: familyRepo, jwtSecret: jwtSecret}
}

type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterResult struct {
	User  *model.User `json:"user"`
	Token string      `json:"token"`
}

func (s *AuthService) Register(input RegisterInput) (*RegisterResult, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	userID := ulid.Make().String()

	user := &model.User{
		ID:           userID,
		FamilyID:     nil,
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: string(hash),
		CreatedAt:    now,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	token, err := s.generateToken(userID, "")
	if err != nil {
		return nil, err
	}

	return &RegisterResult{User: user, Token: token}, nil
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *AuthService) Login(input LoginInput) (string, *model.User, error) {
	user, err := s.userRepo.FindByEmail(input.Email)
	if err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	fid := ""
	if user.FamilyID != nil {
		fid = *user.FamilyID
	}
	token, err := s.generateToken(user.ID, fid)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *AuthService) GenerateToken(userID, familyID string) (string, error) {
	return s.generateToken(userID, familyID)
}

func (s *AuthService) generateToken(userID, familyID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":   userID,
		"family_id": familyID,
		"exp":       time.Now().Add(72 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

func generateInviteCode() string {
	return ulid.Make().String()[:8]
}

func (s *AuthService) GetUserByID(userID string) (*model.User, error) {
	return s.userRepo.FindByID(userID)
}