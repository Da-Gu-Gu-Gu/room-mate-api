package handler

import (
	"errors"
	"net/http"
	"room-mate-api/internal/apiresponse"

	"room-mate-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RoomMember struct {
	roomMemberService *service.RoomMemberService
}

func NewRoomMemberHandler(roomMemberService *service.RoomMemberService) *RoomMember {
	return &RoomMember{roomMemberService: roomMemberService}
}

func (h *RoomMember) GetMyInvitations(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	invitations, err := h.roomMemberService.GetMyInvitations(userID)
	if err != nil {
		apiresponse.Error(c, http.StatusInternalServerError, "could not load invitations")
		return
	}
	apiresponse.Success(c, http.StatusOK, invitations)
}

func (h *RoomMember) GetRoomDetail(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room id")
		return
	}
	members, err := h.roomMemberService.GetRoomDetail(userID, roomID)
	if err != nil {
		respondRoomMemberError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusOK, members)
}

func (h *RoomMember) Invite(c *gin.Context) {
	inviterID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room id")
		return
	}
	var req struct {
		InviteeID uuid.UUID `json:"inviteeId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "inviteeId must be a valid UUID")
		return
	}
	invitation, err := h.roomMemberService.Invite(c.Request.Context(), roomID, inviterID, req.InviteeID)
	if err != nil {
		respondRoomMemberError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusCreated, invitation)
}

func (h *RoomMember) AcceptInvitation(c *gin.Context) {
	h.respondToInvitation(c, true)
}

func (h *RoomMember) DeclineInvitation(c *gin.Context) {
	h.respondToInvitation(c, false)
}

func (h *RoomMember) respondToInvitation(c *gin.Context, accept bool) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	invitationID, err := uuid.Parse(c.Param("invitationId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid invitation id")
		return
	}
	if err := h.roomMemberService.RespondInvitation(c.Request.Context(), invitationID, userID, accept); err != nil {
		respondRoomMemberError(c, err)
		return
	}
	message := "invitation declined"
	if accept {
		message = "invitation accepted; you joined the room"
	}
	apiresponse.Message(c, message)
}

func (h *RoomMember) TransferOwnership(c *gin.Context) {
	ownerID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room id")
		return
	}
	var req struct {
		NewOwnerID uuid.UUID `json:"newOwnerId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "newOwnerId must be a valid UUID")
		return
	}
	if err := h.roomMemberService.TransferOwnership(c.Request.Context(), roomID, ownerID, req.NewOwnerID); err != nil {
		respondRoomMemberError(c, err)
		return
	}
	apiresponse.Message(c, "room ownership transferred successfully")
}

func (h *RoomMember) LeaveRoom(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room id")
		return
	}
	if err := h.roomMemberService.LeaveRoom(c.Request.Context(), roomID, userID); err != nil {
		respondRoomMemberError(c, err)
		return
	}
	apiresponse.Message(c, "you have left the room")
}

func respondRoomMemberError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrRoomMemberForbidden):
		apiresponse.Error(c, http.StatusForbidden, "you do not have permission to perform this action")
	case errors.Is(err, service.ErrAlreadyInRoom), errors.Is(err, service.ErrPendingInvitationExists):
		apiresponse.Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrInvitationNotFound), errors.Is(err, service.ErrNotFound):
		apiresponse.Error(c, http.StatusNotFound, "room, user, or invitation not found")
	case errors.Is(err, service.ErrInvitationNotPending), errors.Is(err, service.ErrOwnerCannotLeave), errors.Is(err, service.ErrCannotTransferToSelf), errors.Is(err, service.ErrTargetNotActiveMember):
		apiresponse.Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrNotActiveRoomMember):
		apiresponse.Error(c, http.StatusBadRequest, err.Error())
	default:
		apiresponse.Error(c, http.StatusInternalServerError, "internal server error")
	}
}
