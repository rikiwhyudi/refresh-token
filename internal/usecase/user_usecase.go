package usecase

import (
	"errors"
	"refresh-token/config"
	"refresh-token/internal/domain/contract"
	"refresh-token/internal/domain/model"
	"refresh-token/utils"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type authUsecase struct {
	userRepo    contract.UserRepository
	sessionRepo contract.UserSessionRepository
}

func NewAuthUsecase(userRepo contract.UserRepository, sessionRepo contract.UserSessionRepository) contract.AuthUsecase {
	return &authUsecase{userRepo: userRepo, sessionRepo: sessionRepo}
}

func (u *authUsecase) Register(name, email, password, deviceID, ipAddress, userAgent string) (*model.User, string, string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", "", errors.New("failed to hash password")
	}

	user := &model.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := u.userRepo.CreateUser(user); err != nil {
		return nil, "", "", errors.New("email already exists or failed to create user")
	}

	accessToken, refreshToken, err := u.generateAndSaveTokens(user, deviceID, ipAddress, userAgent)
	if err != nil {
		return nil, "", "", err
	}

	return user, accessToken, refreshToken, nil
}

func (u *authUsecase) Login(email, password, deviceID, ipAddress, userAgent string) (*model.User, string, string, error) {
	user, err := u.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", "", errors.New("invalid credentials")
		}
		return nil, "", "", errors.New("internal server error")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, "", "", errors.New("invalid credentials")
	}

	accessToken, refreshToken, err := u.generateAndSaveTokens(user, deviceID, ipAddress, userAgent)
	if err != nil {
		return nil, "", "", err
	}

	return user, accessToken, refreshToken, nil
}

func (u *authUsecase) RefreshToken(oldRefreshToken, deviceID, ipAddress, userAgent string) (*model.User, string, string, error) {
	claims, err := utils.ParseToken(oldRefreshToken, config.AppConfig.JWT.RefreshSecret)
	if err != nil {
		return nil, "", "", errors.New("invalid refresh token")
	}

	user, err := u.userRepo.FindByID(claims.UserID)
	if err != nil {
		return nil, "", "", errors.New("user not found")
	}

	session, err := u.sessionRepo.FindSessionByRefreshToken(oldRefreshToken)
	if err != nil {
		return nil, "", "", errors.New("invalid session")
	}

	if session.IsRevoked || time.Now().After(session.ExpiredAt) {
		return nil, "", "", errors.New("session revoked or expired")
	}

	// Revoke old token
	session.IsRevoked = true
	if err := u.sessionRepo.UpdateSession(session); err != nil {
		return nil, "", "", errors.New("failed to revoke old session")
	}

	// Generate and save new tokens
	accessToken, newRefreshToken, err := u.generateAndSaveTokens(user, deviceID, ipAddress, userAgent)
	if err != nil {
		return nil, "", "", err
	}

	return user, accessToken, newRefreshToken, nil
}

func (u *authUsecase) Logout(userID uint, deviceID string) error {
	// Temukan sesi aktif berdasarkan user ID dan device ID
	session, err := u.sessionRepo.FindActiveSessionByDeviceID(userID, deviceID)
	if err != nil {
		return errors.New("invalid session or device not found")
	}

	// Revokasi sesi yang ditemukan
	session.IsRevoked = true
	if err := u.sessionRepo.UpdateSession(session); err != nil {
		return errors.New("failed to revoke session")
	}

	return nil
}

func (u *authUsecase) RevokeAllSessions(userID uint) error {
	sessions, err := u.sessionRepo.FindAllActiveSessions(userID)
	if err != nil {
		return errors.New("failed to find sessions")
	}

	for _, session := range sessions {
		session.IsRevoked = true
		if err := u.sessionRepo.UpdateSession(&session); err != nil {
			return errors.New("failed to revoke sessions")
		}
	}
	return nil
}

func (u *authUsecase) GetUserByID(userID uint) (*model.User, error) {
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (u *authUsecase) generateAndSaveTokens(user *model.User, deviceID, ipAddress, userAgent string) (string, string, error) {
	accessToken, err := utils.GenerateToken(user.ID, config.AppConfig.JWT.AccessSecret, config.AppConfig.JWT.AccessExpiry)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := utils.GenerateToken(user.ID, config.AppConfig.JWT.RefreshSecret, config.AppConfig.JWT.RefreshExpiry)
	if err != nil {
		return "", "", err
	}

	// Periksa apakah sudah ada sesi aktif untuk user dan device ID ini
	existingSession, err := u.sessionRepo.FindActiveSessionByDeviceID(user.ID, deviceID)

	if err == nil {
		// Sesi ditemukan, perbarui refresh token
		existingSession.RefreshToken = refreshToken
		existingSession.ExpiredAt = time.Now().Add(config.AppConfig.JWT.RefreshExpiry)
		existingSession.UpdatedAt = time.Now()
		if err := u.sessionRepo.UpdateSession(existingSession); err != nil {
			return "", "", errors.New("failed to update existing session")
		}
	} else {
		// Sesi tidak ditemukan, buat sesi baru
		session := &model.UserSession{
			UserID:       user.ID,
			DeviceID:     deviceID,
			IPAddress:    ipAddress,
			UserAgent:    userAgent,
			RefreshToken: refreshToken,
			ExpiredAt:    time.Now().Add(config.AppConfig.JWT.RefreshExpiry),
		}

		if err := u.sessionRepo.CreateSession(session); err != nil {
			return "", "", err
		}
	}

	return accessToken, refreshToken, nil
}
