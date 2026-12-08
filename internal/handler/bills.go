package handler

import (
	"net/http"
	"room-mate-api/internal/apiresponse"
	"room-mate-api/internal/service"

	"github.com/gin-gonic/gin"
)

type BillHandler struct {
	billService *service.BillService
}

func NewBillHandler(billService *service.BillService) *BillHandler {
	return &BillHandler{
		billService: billService,
	}
}

// @Summary List Bill Categories
// @ID ListBillCategories
// @Tags Bills
// @Produce json
// @Security BearerAuth
// @Success 200 {object} apiresponse.SuccessResponse{data=[]model.BillCategory} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/bill-categories [get]
func (h *BillHandler) GetBillCategories(c *gin.Context) {
	categories, err := h.billService.GetBillCategories()
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInternalFailure)
		return
	}

	apiresponse.Success(c, http.StatusOK, categories)
}
