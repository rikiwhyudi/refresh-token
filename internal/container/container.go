package container

import (
	"refresh-token/internal/domain/contract"
	"refresh-token/internal/infrastructure"
	"refresh-token/internal/repository"
	"refresh-token/internal/usecase"
)

type Container struct {
	AuthUsecase contract.AuthUsecase
}

func NewContainer() *Container {
	// init DB singleton
	db := infrastructure.GetDB()

	// repo
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewUserSessionRepository(db)

	// usecase
	authUsecase := usecase.NewAuthUsecase(userRepo, sessionRepo)

	return &Container{
		AuthUsecase: authUsecase,
	}
}
