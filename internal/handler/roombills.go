package handler

import (
	"errors"
	"net/http"
	"room-mate-api/internal/apiresponse"

	"room-mate-api/internal/dto"
	"room-mate-api/internal/repository"
	"room-mate-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RoomBillHandler struct {
	roomBillService *service.RoomBillService
}

func NewRoomBillHandler(roomBillService *service.RoomBillService) *RoomBillHandler {
	return &RoomBillHandler{roomBillService: roomBillService}
}

func (h *RoomBillHandler) CreateRoomBill(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room ID")
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	var req dto.RoomBillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	req.RoomID = roomID
	req.CreatedBy = userID

	createdRoomBill, err := h.roomBillService.CreateRoomBill(&req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrRoomBillStorageUnavailable):
			apiresponse.Error(c, http.StatusServiceUnavailable, "image storage is not configured")
		case errors.Is(err, service.ErrInvalidReceiptImageURL):
			apiresponse.Error(c, http.StatusBadRequest, err.Error())
		default:
			respondRoomError(c, err)
		}
		return
	}
	apiresponse.Success(c, http.StatusCreated, createdRoomBill)
}

func (h *RoomBillHandler) GetRoomBills(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room ID")
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	bills, err := h.roomBillService.GetRoomBills(roomID, userID)
	if err != nil {
		respondRoomError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusOK, bills)
}

func (h *RoomBillHandler) GetRoomBillByID(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room ID")
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid bill ID")
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	bill, err := h.roomBillService.GetRoomBillByID(roomID, billID, userID)
	if err != nil {
		respondRoomError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusOK, bill)
}

func (h *RoomBillHandler) CreateRoomBillShares(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room ID")
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid bill ID")
		return
	}
	requesterID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	var req dto.CreateRoomBillSharesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	shares, err := h.roomBillService.CreateRoomBillShares(roomID, billID, requesterID, &req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRoomBillNotFound):
			apiresponse.Error(c, http.StatusNotFound, "room bill not found")
		case errors.Is(err, repository.ErrRoomBillShareForbidden):
			apiresponse.Error(c, http.StatusForbidden, "you or one of the selected users is not an active member of this room")
		case errors.Is(err, repository.ErrRoomBillShareTotal), errors.Is(err, repository.ErrInvalidRoomBillShares):
			apiresponse.Error(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, repository.ErrRoomBillSharesAlreadyAssigned):
			apiresponse.Error(c, http.StatusConflict, err.Error())
		default:
			apiresponse.Error(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	apiresponse.Success(c, http.StatusCreated, gin.H{"members": shares})
}

func (h *RoomBillHandler) GetRoomBillShares(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room ID")
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid bill ID")
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	shares, err := h.roomBillService.GetRoomBillShares(roomID, billID, userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRoomBillNotFound):
			apiresponse.Error(c, http.StatusNotFound, "room bill not found")
		case errors.Is(err, repository.ErrRoomBillShareForbidden):
			apiresponse.Error(c, http.StatusForbidden, "you are not an active member of this room")
		default:
			apiresponse.Error(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	apiresponse.Success(c, http.StatusOK, gin.H{"members": shares})
}

func (h *RoomBillHandler) CreateRoomBillPayment(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room ID")
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid bill ID")
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	var req dto.CreateRoomBillPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	payment, err := h.roomBillService.CreateRoomBillPayment(roomID, billID, userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRoomBillNotFound):
			apiresponse.Error(c, http.StatusNotFound, "room bill not found")
		default:
			apiresponse.Error(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	apiresponse.Success(c, http.StatusCreated, payment)
}

// ApproveRoomBillPayment approves a pending payment. Only the bill creator
// can perform this action.
func (h *RoomBillHandler) ApproveRoomBillPayment(c *gin.Context) {
	h.reviewRoomBillPayment(c, true)
}

// RejectRoomBillPayment rejects a pending payment. Only the bill creator
// can perform this action.
func (h *RoomBillHandler) RejectRoomBillPayment(c *gin.Context) {
	h.reviewRoomBillPayment(c, false)
}

func (h *RoomBillHandler) reviewRoomBillPayment(c *gin.Context, approved bool) {
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid room ID")
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid bill ID")
		return
	}
	paymentID, err := uuid.Parse(c.Param("paymentId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "invalid payment ID")
		return
	}
	reviewerID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	payment, err := h.roomBillService.ReviewRoomBillPayment(roomID, billID, paymentID, reviewerID, approved)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRoomBillNotFound), errors.Is(err, repository.ErrRoomBillPaymentNotFound):
			apiresponse.Error(c, http.StatusNotFound, "room bill or payment not found")
		case errors.Is(err, repository.ErrRoomBillReviewForbidden):
			apiresponse.Error(c, http.StatusForbidden, "only the bill creator can review payments")
		case errors.Is(err, repository.ErrRoomBillPaymentNotPending):
			apiresponse.Error(c, http.StatusConflict, "payment has already been reviewed")
		default:
			apiresponse.Error(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	apiresponse.Success(c, http.StatusOK, payment)
}
