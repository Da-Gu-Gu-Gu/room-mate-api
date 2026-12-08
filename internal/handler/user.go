package handler

import (
	"net/http"
	"room-mate-api/internal/apiresponse"
	"room-mate-api/internal/dto"
	"room-mate-api/internal/middleware"
	"room-mate-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	userList, err := h.userService.GetUsers()
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeAccessForbidden)
		return
	}
	apiresponse.Success(c, 200, userList)

}

// @Summary Get Own Profile
// @ID GetOwnProfile
// @Tags Account
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse{data=model.User} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUserById(c *gin.Context) {
	actorID, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
		return
	}
	userId, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidUserID)
		return
	}
	if userId != actorID {
		apiresponse.Error(c, apiresponse.CodeProfileForbidden)
		return
	}
	user, err := h.userService.GetUserById(userId)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	apiresponse.Success(c, 200, user)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.UserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	user, err := h.userService.CreateUser(&req)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInternalFailure)
		return
	}
	apiresponse.Success(c, http.StatusCreated, user)

}

// @Summary Update Profile
// @ID UpdateProfile
// @Tags Account
// @Produce json
// @Security BearerAuth
// @Accept json
// @Param body body dto.UserUpdateRequest true "Request body"
// @Success 200 {object} apiresponse.SuccessResponse{data=model.User} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/users [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	var userPayload dto.UserUpdateRequest
	if err := c.ShouldBindJSON(&userPayload); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	updatedUser, err := h.userService.UpdateUser(userId, &userPayload)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	apiresponse.Success(c, 200, updatedUser)

}

// @Summary Delete Account
// @ID DeleteAccount
// @Tags Account
// @Produce json
// @Security BearerAuth
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/users [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	if err := h.userService.DeleteUser(userId); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}

	apiresponse.Message(c, "User deleted successfully")

}

// @Summary Select Theme
// @ID SelectTheme
// @Tags Themes
// @Produce json
// @Security BearerAuth
// @Accept json
// @Param body body dto.UserThemeRequest true "Request body"
// @Success 200 {object} apiresponse.SuccessResponse{data=model.UserTheme} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/users/theme [post]
func (h *UserHandler) CreateUserTheme(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	var req *dto.UserThemeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}

	userTheme, err := h.userService.CreateUserTheme(userId, req)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}

	apiresponse.Success(c, 200, userTheme)
}

// @Summary Current Theme
// @ID CurrentTheme
// @Tags Themes
// @Produce json
// @Security BearerAuth
// @Success 200 {object} apiresponse.SuccessResponse{data=model.UserTheme} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/users/theme [get]
func (h *UserHandler) GetUserTheme(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	user, err := h.userService.GetUserTheme(userId)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	apiresponse.Success(c, 200, user)
}

// @Summary Current Account
// @ID CurrentAccount
// @Tags Account
// @Produce json
// @Security BearerAuth
// @Success 200 {object} apiresponse.SuccessResponse{data=dto.MeResponse} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/me [get]
func (h *UserHandler) GetAboutMe(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	//
	response, err := h.userService.GetAboutMe(userId)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	apiresponse.Success(c, 200, response)
}
