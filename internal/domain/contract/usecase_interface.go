package contract

import (
	"refresh-token/internal/domain/model"
)

type AuthUsecase interface {
	Register(name, email, password, deviceID, ipAddress, userAgent string) (*model.User, string, string, error)
	Login(email, password, deviceID, ipAddress, userAgent string) (*model.User, string, string, error)
	RefreshToken(oldRefreshToken, deviceID, ipAddress, userAgent string) (*model.User, string, string, error)
	GetUserByID(userID uint) (*model.User, error)
	Logout(userID uint, refreshToken string) error
	RevokeAllSessions(userID uint) error
}
