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

// @Summary List Invitations
// @ID ListInvitations
// @Tags Invitations
// @Produce json
// @Security BearerAuth
// @Success 200 {object} apiresponse.SuccessResponse{data=[]model.Invitation} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/invitations [get]
func (h *RoomMember) GetMyInvitations(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	invitations, err := h.roomMemberService.GetMyInvitations(userID)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInternalFailure)
		return
	}
	apiresponse.Success(c, http.StatusOK, invitations)
}

// @Summary List Members
// @ID ListMembers
// @Tags Rooms
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse{data=[]model.RoomMember} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/members [get]
func (h *RoomMember) GetRoomDetail(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	members, err := h.roomMemberService.GetRoomDetail(userID, roomID)
	if err != nil {
		respondRoomMemberError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusOK, members)
}

// @Summary Invite Member
// @ID InviteMember
// @Tags Invitations
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Accept json
// @Param body body handler.InviteRequest true "Request body"
// @Success 201 {object} apiresponse.SuccessResponse{data=model.Invitation} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/invitations [post]
func (h *RoomMember) Invite(c *gin.Context) {
	inviterID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	var req InviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidInviteeID)
		return
	}
	invitation, err := h.roomMemberService.Invite(c.Request.Context(), roomID, inviterID, req.InviteeID)
	if err != nil {
		respondRoomMemberError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusCreated, invitation)
}

// @Summary Accept Invitation
// @ID AcceptInvitation
// @Tags Invitations
// @Produce json
// @Security BearerAuth
// @Param invitationId path string true "invitationId" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/invitations/{invitationId}/accept [post]
func (h *RoomMember) AcceptInvitation(c *gin.Context) {
	h.respondToInvitation(c, true)
}

// @Summary Decline Invitation
// @ID DeclineInvitation
// @Tags Invitations
// @Produce json
// @Security BearerAuth
// @Param invitationId path string true "invitationId" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/invitations/{invitationId}/decline [post]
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
		apiresponse.Error(c, apiresponse.CodeInvalidInvitationID)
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

// @Summary Transfer Ownership
// @ID TransferOwnership
// @Tags Rooms
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Accept json
// @Param body body handler.TransferRequest true "Request body"
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/transfer-ownership [post]
func (h *RoomMember) TransferOwnership(c *gin.Context) {
	ownerID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidOwnerID)
		return
	}
	if err := h.roomMemberService.TransferOwnership(c.Request.Context(), roomID, ownerID, req.NewOwnerID); err != nil {
		respondRoomMemberError(c, err)
		return
	}
	apiresponse.Message(c, "room ownership transferred successfully")
}

// @Summary Leave Room
// @ID LeaveRoom
// @Tags Rooms
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/leave [post]
func (h *RoomMember) LeaveRoom(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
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
		apiresponse.Error(c, apiresponse.CodeRoomForbidden)
	case errors.Is(err, service.ErrAlreadyInRoom):
		apiresponse.Error(c, apiresponse.CodeAlreadyInRoom)
	case errors.Is(err, service.ErrPendingInvitationExists):
		apiresponse.Error(c, apiresponse.CodePendingInvitationExists)
	case errors.Is(err, service.ErrInvitationNotFound):
		apiresponse.Error(c, apiresponse.CodeInvitationNotFound)
	case errors.Is(err, service.ErrNotFound):
		apiresponse.Error(c, apiresponse.CodeResourceNotFound)
	case errors.Is(err, service.ErrInvitationNotPending):
		apiresponse.Error(c, apiresponse.CodeInvitationNotPending)
	case errors.Is(err, service.ErrOwnerCannotLeave):
		apiresponse.Error(c, apiresponse.CodeOwnerCannotLeave)
	case errors.Is(err, service.ErrCannotTransferToSelf):
		apiresponse.Error(c, apiresponse.CodeCannotTransferToSelf)
	case errors.Is(err, service.ErrTargetNotActiveMember):
		apiresponse.Error(c, apiresponse.CodeTargetNotActiveMember)
	case errors.Is(err, service.ErrNotActiveRoomMember):
		apiresponse.Error(c, apiresponse.CodeNotActiveRoomMember)
	default:
		apiresponse.Error(c, apiresponse.CodeInternalFailure)
	}
}

type InviteRequest struct {
	InviteeID uuid.UUID `json:"inviteeId" binding:"required"`
}

type TransferRequest struct {
	NewOwnerID uuid.UUID `json:"newOwnerId" binding:"required"`
}
