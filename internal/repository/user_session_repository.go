package repository

import (
	"refresh-token/internal/domain/contract"
	"refresh-token/internal/domain/model"

	"gorm.io/gorm"
)

type userSessionRepository struct {
	db *gorm.DB
}

func NewUserSessionRepository(db *gorm.DB) contract.UserSessionRepository {
	return &userSessionRepository{db: db}
}

func (r *userSessionRepository) CreateSession(session *model.UserSession) error {
	return r.db.Create(session).Error
}

func (r *userSessionRepository) UpdateSession(session *model.UserSession) error {
	return r.db.Save(session).Error
}

func (r *userSessionRepository) FindActiveSessionByDeviceID(userID uint, deviceID string) (*model.UserSession, error) {
	var session model.UserSession
	err := r.db.Where("user_id = ? AND device_id = ? AND is_revoked = ?", userID, deviceID, false).First(&session).Error
	return &session, err
}

func (r *userSessionRepository) FindSessionByRefreshToken(token string) (*model.UserSession, error) {
	var session model.UserSession
	err := r.db.Where("refresh_token = ?", token).First(&session).Error
	return &session, err
}

func (r *userSessionRepository) FindAllActiveSessions(userID uint) ([]model.UserSession, error) {
	var sessions []model.UserSession
	err := r.db.Where("user_id = ? AND is_revoked = ?", userID, false).Find(&sessions).Error
	return sessions, err
}
