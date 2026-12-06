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
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
		return
	}

	var req dto.RoomBillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	req.RoomID = roomID
	req.CreatedBy = userID

	createdRoomBill, err := h.roomBillService.CreateRoomBill(&req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrRoomBillStorageUnavailable):
			apiresponse.Error(c, apiresponse.CodeStorageUnavailable)
		case errors.Is(err, service.ErrInvalidReceiptImageURL):
			apiresponse.Error(c, apiresponse.CodeInvalidReceipt)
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
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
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
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidBillID)
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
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
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidBillID)
		return
	}
	requesterID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
		return
	}

	var req dto.CreateRoomBillSharesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}

	shares, err := h.roomBillService.CreateRoomBillShares(roomID, billID, requesterID, &req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRoomBillNotFound):
			apiresponse.Error(c, apiresponse.CodeBillNotFound)
		case errors.Is(err, repository.ErrRoomBillShareForbidden):
			apiresponse.Error(c, apiresponse.CodeShareForbidden)
		case errors.Is(err, repository.ErrRoomBillShareTotal):
			apiresponse.Error(c, apiresponse.CodeShareTotalMismatch)
		case errors.Is(err, repository.ErrInvalidRoomBillShares):
			apiresponse.Error(c, apiresponse.CodeInvalidShares)
		case errors.Is(err, repository.ErrRoomBillSharesAlreadyAssigned):
			apiresponse.Error(c, apiresponse.CodeSharesAlreadyAssigned)
		default:
			apiresponse.Error(c, apiresponse.CodeInternalFailure)
		}
		return
	}
	apiresponse.Success(c, http.StatusCreated, gin.H{"members": shares})
}

func (h *RoomBillHandler) GetRoomBillShares(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidBillID)
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
		return
	}

	shares, err := h.roomBillService.GetRoomBillShares(roomID, billID, userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRoomBillNotFound):
			apiresponse.Error(c, apiresponse.CodeBillNotFound)
		case errors.Is(err, repository.ErrRoomBillShareForbidden):
			apiresponse.Error(c, apiresponse.CodeShareForbidden)
		default:
			apiresponse.Error(c, apiresponse.CodeInternalFailure)
		}
		return
	}
	apiresponse.Success(c, http.StatusOK, gin.H{"members": shares})
}

func (h *RoomBillHandler) CreateRoomBillPayment(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidBillID)
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
		return
	}

	var req dto.CreateRoomBillPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}

	payment, err := h.roomBillService.CreateRoomBillPayment(roomID, billID, userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrPaymentAmount):
			apiresponse.Error(c, apiresponse.CodeInvalidPaymentAmount)
		case errors.Is(err, repository.ErrRoomBillNotFound):
			apiresponse.Error(c, apiresponse.CodeBillNotFound)
		default:
			apiresponse.Error(c, apiresponse.CodeInternalFailure)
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
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return
	}
	billID, err := uuid.Parse(c.Param("billId"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidBillID)
		return
	}
	paymentID, err := uuid.Parse(c.Param("paymentId"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidPaymentID)
		return
	}
	reviewerID, ok := currentUserID(c)
	if !ok {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
		return
	}

	payment, err := h.roomBillService.ReviewRoomBillPayment(roomID, billID, paymentID, reviewerID, approved)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRoomBillNotFound):
			apiresponse.Error(c, apiresponse.CodeBillNotFound)
		case errors.Is(err, repository.ErrRoomBillPaymentNotFound):
			apiresponse.Error(c, apiresponse.CodePaymentNotFound)
		case errors.Is(err, repository.ErrRoomBillReviewForbidden):
			apiresponse.Error(c, apiresponse.CodeReviewForbidden)
		case errors.Is(err, repository.ErrRoomBillPaymentNotPending):
			apiresponse.Error(c, apiresponse.CodePaymentAlreadyReviewed)
		default:
			apiresponse.Error(c, apiresponse.CodeInternalFailure)
		}
		return
	}
	apiresponse.Success(c, http.StatusOK, payment)
}
