package contract

import "refresh-token/internal/domain/model"

type UserRepository interface {
	CreateUser(user *model.User) error
	FindByEmail(email string) (*model.User, error)
	FindByID(id uint) (*model.User, error)
}

type UserSessionRepository interface {
	CreateSession(session *model.UserSession) error
	UpdateSession(session *model.UserSession) error
	FindActiveSessionByDeviceID(userID uint, deviceID string) (*model.UserSession, error)
	FindSessionByRefreshToken(token string) (*model.UserSession, error)
	FindAllActiveSessions(userID uint) ([]model.UserSession, error)
}
