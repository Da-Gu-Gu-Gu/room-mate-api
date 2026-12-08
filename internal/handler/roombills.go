package handler

import (
	"errors"
	"net/http"
	"room-mate-api/internal/apiresponse"
	"room-mate-api/internal/model"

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

// @Summary Create Bill
// @ID CreateBill
// @Tags Bills
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Accept json
// @Param body body dto.RoomBillRequest true "Request body"
// @Success 201 {object} apiresponse.SuccessResponse{data=model.RoomBill} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/bills [post]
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

// @Summary List Bills
// @ID ListBills
// @Tags Bills
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse{data=[]model.RoomBill} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/bills [get]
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

// @Summary Get Bill
// @ID GetBill
// @Tags Bills
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param billId path string true "billId" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse{data=model.RoomBill} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/bills/{billId} [get]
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

// @Summary Assign Shares
// @ID AssignShares
// @Tags Bills
// @Produce json
// @Description Assign once per bill. Use active user IDs and positive amounts whose sum equals the bill total.
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param billId path string true "billId" Format(uuid)
// @Accept json
// @Param body body dto.CreateRoomBillSharesRequest true "Request body"
// @Success 201 {object} apiresponse.SuccessResponse{data=handler.BillSharesResponse} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/bills/{billId}/shares [post]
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
	apiresponse.Success(c, http.StatusCreated, BillSharesResponse{Members: shares})
}

// @Summary List Shares
// @ID ListShares
// @Tags Bills
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param billId path string true "billId" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse{data=handler.BillSharesResponse} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/bills/{billId}/shares [get]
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
	apiresponse.Success(c, http.StatusOK, BillSharesResponse{Members: shares})
}

// @Summary Submit Payment
// @ID SubmitPayment
// @Tags Bills
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param billId path string true "billId" Format(uuid)
// @Accept json
// @Param body body dto.CreateRoomBillPaymentRequest true "Request body"
// @Success 201 {object} apiresponse.SuccessResponse{data=model.RoomBillPayment} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/bills/{billId}/payments [post]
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
// @Summary Approve Payment
// @ID ApprovePayment
// @Tags Bills
// @Produce json
// @Description The bill creator reviews a pending payment.
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param billId path string true "billId" Format(uuid)
// @Param paymentId path string true "paymentId" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse{data=model.RoomBillPayment} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure 409 {object} apiresponse.ErrorResponse "This payment has already been reviewed. (code 1088)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/bills/{billId}/payments/{paymentId}/approve [post]
func (h *RoomBillHandler) ApproveRoomBillPayment(c *gin.Context) {
	h.reviewRoomBillPayment(c, true)
}

// RejectRoomBillPayment rejects a pending payment. Only the bill creator
// can perform this action.
// @Summary Reject Payment
// @ID RejectPayment
// @Tags Bills
// @Produce json
// @Description The bill creator reviews a pending payment.
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param billId path string true "billId" Format(uuid)
// @Param paymentId path string true "paymentId" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse{data=model.RoomBillPayment} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure 409 {object} apiresponse.ErrorResponse "This payment has already been reviewed. (code 1088)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/bills/{billId}/payments/{paymentId}/reject [post]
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

type BillSharesResponse struct {
	Members []*model.RoomBillShare `json:"members" validate:"required"`
}
