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

func (h *BillHandler) GetBillCategories(c *gin.Context) {
	categories, err := h.billService.GetBillCategories()
	if err != nil {
		apiresponse.Error(c, http.StatusInternalServerError, "Failed to retrieve bill categories")
		return
	}

	apiresponse.Success(c, http.StatusOK, categories)
}
