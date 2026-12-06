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
		apiresponse.Error(c, http.StatusForbidden, "Something Wrong with user")
		return
	}
	apiresponse.Success(c, 200, userList)

}

func (h *UserHandler) GetUserById(c *gin.Context) {
	actorID, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}
	userId, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid user id")
		return
	}
	if userId != actorID {
		apiresponse.Error(c, http.StatusForbidden, "you can only access your own profile")
		return
	}
	user, err := h.userService.GetUserById(userId)
	if err != nil {
		apiresponse.Error(c, 400, err.Error())
		return
	}
	apiresponse.Success(c, 200, user)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.UserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, 400, "Bad request")
		return
	}
	user, err := h.userService.CreateUser(&req)
	if err != nil {
		apiresponse.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	apiresponse.Success(c, http.StatusCreated, user)

}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	var userPayload dto.UserUpdateRequest
	if err := c.ShouldBindJSON(&userPayload); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	updatedUser, err := h.userService.UpdateUser(userId, &userPayload)
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	apiresponse.Success(c, 200, updatedUser)

}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.userService.DeleteUser(userId); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	apiresponse.Message(c, "User deleted successfully")

}

func (h *UserHandler) CreateUserTheme(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	var req *dto.UserThemeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, 400, "Bad Request")
		return
	}

	userTheme, err := h.userService.CreateUserTheme(userId, req)
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	apiresponse.Success(c, 200, userTheme)
}

func (h *UserHandler) GetUserTheme(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, 400, "Bad Request")
		return
	}
	user, err := h.userService.GetUserTheme(userId)
	if err != nil {
		apiresponse.Error(c, 400, err.Error())
		return
	}
	apiresponse.Success(c, 200, user)
}

func (h *UserHandler) GetAboutMe(c *gin.Context) {
	userId, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, 400, "Bad Request")
		return
	}
	//
	response, err := h.userService.GetAboutMe(userId)
	if err != nil {
		apiresponse.Error(c, 400, err.Error())
		return
	}
	apiresponse.Success(c, 200, response)
}
