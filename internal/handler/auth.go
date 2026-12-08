package handler

import (
	"errors"
	"net/http"
	"room-mate-api/internal/apiresponse"
	"room-mate-api/internal/dto"
	"room-mate-api/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(
	authService *service.AuthService,
) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// @Summary Google Login
// @ID GoogleLogin
// @Tags Sign-in
// @Produce json
// @Accept json
// @Param body body dto.SocialLoginRequest true "Request body"
// @Success 200 {object} apiresponse.SuccessResponse{data=dto.AuthResponse} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/auth/google [post]
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	var req dto.SocialLoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}

	user, accessToken, err := h.authService.LoginWithGoogle(
		c.Request.Context(),
		req.IdToken,
	)
	if err != nil {
		if errors.Is(err, service.ErrEmailUnverified) {
			apiresponse.Error(c, apiresponse.CodeEmailUnverified)
		} else {
			apiresponse.Error(c, apiresponse.CodeSignInFailed)
		}
		return
	}

	apiresponse.Success(c, http.StatusOK, dto.AuthResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		User: dto.UserResponse{
			ID:         user.ID,
			Name:       user.Name,
			Email:      user.Email,
			ProfileUrl: user.ProfileUrl,
			CreatedAt:  user.CreatedAt,
			UpdatedAt:  user.UpdatedAt,
		},
	})
}

// @Summary Apple Login
// @ID AppleLogin
// @Tags Sign-in
// @Produce json
// @Accept json
// @Param body body dto.SocialLoginRequest true "Request body"
// @Success 200 {object} apiresponse.SuccessResponse{data=dto.AuthResponse} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/auth/apple [post]
func (h *AuthHandler) LoginWithApple(c *gin.Context) {
	ctx := c.Request.Context()
	var rawToken dto.SocialLoginRequest
	err := c.ShouldBindJSON(&rawToken)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	user, accessToken, err := h.authService.LoginWithApple(ctx, rawToken.IdToken)
	if err != nil {
		if errors.Is(err, service.ErrEmailUnverified) {
			apiresponse.Error(c, apiresponse.CodeEmailUnverified)
		} else {
			apiresponse.Error(c, apiresponse.CodeSignInFailed)
		}
		return
	}
	apiresponse.Success(c, http.StatusOK, dto.AuthResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		User: dto.UserResponse{
			ID:         user.ID,
			Email:      user.Email,
			ProfileUrl: user.ProfileUrl,
			Name:       user.Name,
		},
	})
}
