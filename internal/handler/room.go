package handler

import (
	"errors"
	"net/http"
	"room-mate-api/internal/apiresponse"
	"room-mate-api/internal/repository"

	"room-mate-api/internal/dto"
	"room-mate-api/internal/middleware"
	"room-mate-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RoomHandler struct {
	roomService *service.RoomService
}

func NewRoomHandler(roomService *service.RoomService) *RoomHandler {
	return &RoomHandler{roomService: roomService}
}

func currentUserID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.GetString(middleware.UserIDContextKey))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
		return uuid.Nil, false
	}
	return id, true
}

func respondRoomError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrRoomBillNotFound):
		apiresponse.Error(c, apiresponse.CodeBillNotFound)
	case errors.Is(err, service.ErrForbidden), errors.Is(err, repository.ErrRoomMemberForbidden):
		apiresponse.Error(c, apiresponse.CodeRoomForbidden)
	case errors.Is(err, service.ErrNotFound):
		apiresponse.Error(c, apiresponse.CodeRoomNotFound)
	case errors.Is(err, service.ErrAlreadyInRoom):
		apiresponse.Error(c, apiresponse.CodeAlreadyInRoom)
	default:
		apiresponse.Error(c, apiresponse.CodeInternalFailure)
	}
}

func (h *RoomHandler) CreateRoom(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var payload dto.RoomRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	payload.CreatedBy = userID

	createdRoom, err := h.roomService.CreateRoom(c.Request.Context(), &payload)
	if err != nil {
		respondRoomError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusCreated, createdRoom)
}

func (h *RoomHandler) GetRoomById(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	room, err := h.roomService.GetRoomById(userID, roomID)
	if err != nil {
		respondRoomError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusOK, room)
}

func (h *RoomHandler) UpdateRoom(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	var payload dto.UpdateRoomRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	updatedRoom, err := h.roomService.UpdateRoom(userID, roomID, &payload)
	if err != nil {
		respondRoomError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusOK, updatedRoom)
}

func (h *RoomHandler) DeleteRoom(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	if err := h.roomService.DeleteRoom(userID, roomID); err != nil {
		respondRoomError(c, err)
		return
	}
	apiresponse.Message(c, "room deleted successfully")
}
