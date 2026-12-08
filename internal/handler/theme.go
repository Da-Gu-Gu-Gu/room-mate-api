package handler

import (
	"log"
	"net/http"
	"room-mate-api/internal/apiresponse"
	"room-mate-api/internal/dto"
	"room-mate-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ThemeHandler struct {
	themeService *service.ThemeService
}

func NewThemeHandler(themeService *service.ThemeService) *ThemeHandler {
	return &ThemeHandler{
		themeService: themeService,
	}
}

func (h *ThemeHandler) GetThemeById(c *gin.Context) {
	themeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidThemeID)
		return
	}
	// log.Println("Received theme ID:", themeID)
	if themeID == uuid.Nil {
		apiresponse.Error(c, apiresponse.CodeThemeIDRequired)
		return
	}

	theme, err := h.themeService.GetByThemeID(themeID)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeThemeNotFound)
		return
	}

	apiresponse.Success(c, 200, theme)
}

// @Summary List Themes
// @ID ListThemes
// @Tags Themes
// @Produce json
// @Security BearerAuth
// @Success 200 {object} apiresponse.SuccessResponse{data=[]model.Theme} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/themes [get]
func (h *ThemeHandler) GetThemes(c *gin.Context) {
	thems, err := h.themeService.GetThemes()
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeThemeNotFound)
		return
	}
	apiresponse.Success(c, 200, thems)
}

func (h *ThemeHandler) CreateTheme(c *gin.Context) {
	var req dto.ThemeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Print("here got error")
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	theme, err := h.themeService.CreateTheme(&req)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInternalFailure)
		return
	}
	apiresponse.Success(c, http.StatusCreated, theme)
}

func (h *ThemeHandler) UpdateTheme(c *gin.Context) {
	themeId, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidThemeID)
		return
	}
	var req dto.UpdateThemeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	updatedTheme, err := h.themeService.UpdateTheme(themeId, &req)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRequest)
		return
	}
	apiresponse.Success(c, http.StatusCreated, updatedTheme)

}

func (h *ThemeHandler) DeleteTheme(c *gin.Context) {
	themeId, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidThemeID)
		return
	}
	err = h.themeService.DeleteTheme(themeId)
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeThemeNotFound)
		return
	}
	apiresponse.Message(c, "Theme deleted successfully")

}
