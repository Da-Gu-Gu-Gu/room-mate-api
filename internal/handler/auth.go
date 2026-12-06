package handler

import (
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

func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	var req dto.SocialLoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}

	user, accessToken, err := h.authService.LoginWithGoogle(
		c.Request.Context(),
		req.IdToken,
	)
	if err != nil {
		apiresponse.Error(c, http.StatusUnauthorized, err.Error())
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

func (h *AuthHandler) LoginWithApple(c *gin.Context) {
	ctx := c.Request.Context()
	var rawToken dto.SocialLoginRequest
	err := c.ShouldBindJSON(&rawToken)
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	user, accessToken, err := h.authService.LoginWithApple(ctx, rawToken.IdToken)
	if err != nil {
		apiresponse.Error(c, http.StatusUnauthorized, err.Error())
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
