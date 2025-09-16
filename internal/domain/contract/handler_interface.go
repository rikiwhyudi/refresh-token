package contract

import "github.com/labstack/echo/v4"

type AuthHandler interface {
	Register(c echo.Context) error
	Login(c echo.Context) error
	RefreshToken(c echo.Context) error
	Logout(c echo.Context) error
	RevokeAllSessions(c echo.Context) error
	GetMyProfile(c echo.Context) error
}
