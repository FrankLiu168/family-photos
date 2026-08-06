package service

import (
	"errors"
	"time"

	"github.com/oklog/ulid/v2"
	"golang.org/x/crypto/bcrypt"

	"github.com/ted/family-photos/internal/model"
	"github.com/ted/family-photos/internal/repository"
)

type FamilyService struct {
	familyRepo *repository.FamilyRepo
	userRepo   *repository.UserRepo
}

func NewFamilyService(familyRepo *repository.FamilyRepo, userRepo *repository.UserRepo) *FamilyService {
	return &FamilyService{familyRepo: familyRepo, userRepo: userRepo}
}

func (s *FamilyService) Create(name string, userID string) (*model.Family, string, error) {
	familyID := ulid.Make().String()
	now := time.Now()

	family := &model.Family{
		ID:         familyID,
		Name:       name,
		InviteCode: ulid.Make().String()[:8],
		CreatedAt:  now,
		CreatedBy:  userID,
	}

	if err := s.familyRepo.Create(family); err != nil {
		return nil, "", err
	}

	if err := s.userRepo.UpdateFamilyID(userID, familyID); err != nil {
		return nil, "", err
	}

	return family, familyID, nil
}

func (s *FamilyService) JoinWithUser(userID, inviteCode string) (*model.Family, string, error) {
	family, err := s.familyRepo.FindByInviteCode(inviteCode)
	if err != nil {
		return nil, "", errors.New("invalid invite code")
	}

	if err := s.userRepo.UpdateFamilyID(userID, family.ID); err != nil {
		return nil, "", err
	}

	return family, family.ID, nil
}

func (s *FamilyService) Join(familyID, inviteCode, userName, email, password string) (*model.User, error) {
	family, err := s.familyRepo.FindByInviteCode(inviteCode)
	if err != nil || family.ID != familyID {
		return nil, errors.New("invalid invite code")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		ID:           ulid.Make().String(),
		FamilyID:     &familyID,
		Name:         userName,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *FamilyService) GetMembers(familyID string) ([]model.User, error) {
	return s.userRepo.FindByFamilyID(familyID)
}

func (s *FamilyService) RemoveMember(familyID, userID, requesterID string) error {
	if requesterID == userID {
		return errors.New("不能移除自己")
	}

	family, err := s.familyRepo.FindByID(familyID)
	if err != nil {
		return errors.New("family not found")
	}
	if family.CreatedBy != requesterID {
		return errors.New("只有建立者才能移除成員")
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return errors.New("user not found")
	}
	if user.FamilyID == nil || *user.FamilyID != familyID {
		return errors.New("user not in this family")
	}

	count, err := s.userRepo.CountByFamilyID(familyID)
	if err != nil {
		return err
	}
	if count <= 1 {
		return errors.New("cannot remove the last member")
	}

	return s.userRepo.UpdateFamilyID(userID, "")
}

func (s *FamilyService) RegenerateInviteCode(familyID string) (string, error) {
	code := ulid.Make().String()[:8]
	if err := s.familyRepo.UpdateInviteCode(familyID, code); err != nil {
		return "", err
	}
	return code, nil
}

func (s *FamilyService) GetFamily(familyID string) (*model.Family, error) {
	return s.familyRepo.FindByID(familyID)
}

func (s *FamilyService) Leave(familyID, userID string) (string, error) {
	family, err := s.familyRepo.FindByID(familyID)
	if err != nil {
		return "", errors.New("family not found")
	}

	members, err := s.userRepo.FindByFamilyID(familyID)
	if err != nil {
		return "", err
	}

	if len(members) <= 1 {
		return "", errors.New("家庭已無其他成員，無法退出。請使用刪除家庭功能")
	}

	isCreator := family.CreatedBy == userID

	if err := s.userRepo.UpdateFamilyID(userID, ""); err != nil {
		return "", err
	}

	if isCreator {
		newOwnerID := ""
		for _, m := range members {
			if m.ID != userID {
				newOwnerID = m.ID
				break
			}
		}
		if newOwnerID != "" {
			if err := s.familyRepo.UpdateCreatedBy(familyID, newOwnerID); err != nil {
				return "", err
			}
			return newOwnerID, nil
		}
	}

	return "", nil
}

func (s *FamilyService) Delete(familyID, userID string) error {
	members, err := s.userRepo.FindByFamilyID(familyID)
	if err != nil {
		return errors.New("family not found")
	}

	if len(members) > 1 {
		return errors.New("家庭還有其他成員，無法刪除")
	}

	if len(members) == 0 {
		return errors.New("family not found")
	}

	member := members[0]
	if member.ID != userID {
		return errors.New("只有家庭成員才能刪除家庭")
	}

	if err := s.userRepo.UpdateFamilyID(userID, ""); err != nil {
		return err
	}
	if err := s.familyRepo.Delete(familyID); err != nil {
		return err
	}
	return nil
}