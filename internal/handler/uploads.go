package handler

import (
	"errors"
	"io"
	"net/http"
	"room-mate-api/internal/apiresponse"

	"room-mate-api/internal/service"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gin-gonic/gin"
)

const maxImageUploadSize = 5 << 20 // 5 MB

type UploadHandler struct {
	uploadService *service.UploadService
}

func NewUploadHandler(uploadService *service.UploadService) *UploadHandler {
	return &UploadHandler{uploadService: uploadService}
}

// UploadImage is a generic authenticated image upload endpoint.
// Multipart form field: image.
// @Summary Upload Image
// @ID UploadImage
// @Tags Uploads
// @Produce json
// @Description Send JPEG, PNG or WebP in the image field (up to 5 MiB).
// @Security BearerAuth
// @Accept mpfd
// @Param image formData file true "Image file"
// @Success 201 {object} apiresponse.SuccessResponse{data=handler.ImageUploadResponse} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure 413 {object} apiresponse.ErrorResponse "Image must be 5 MB or smaller (code 1051)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/uploads/images [post]
func (h *UploadHandler) UploadImage(c *gin.Context) {
	if _, ok := currentUserID(c); !ok {
		apiresponse.Error(c, apiresponse.CodeInvalidIdentity)
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImageUploadSize+(1<<20))
	fileHeader, err := c.FormFile("image")
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeImageRequired)
		return
	}
	if fileHeader.Size > maxImageUploadSize {
		apiresponse.Error(c, apiresponse.CodeImageTooLarge)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeImageUnreadable)
		return
	}
	defer file.Close()

	imageBytes, err := io.ReadAll(io.LimitReader(file, maxImageUploadSize+1))
	if err != nil || len(imageBytes) > maxImageUploadSize {
		apiresponse.Error(c, apiresponse.CodeImageTooLarge)
		return
	}

	detected := mimetype.Detect(imageBytes)
	allowedTypes := map[string]string{
		"image/jpeg": "jpg",
		"image/png":  "png",
		"image/webp": "webp",
	}
	extension, ok := allowedTypes[detected.String()]
	if !ok {
		apiresponse.Error(c, apiresponse.CodeImageFormat)
		return
	}

	imageURL, err := h.uploadService.UploadImage(imageBytes, detected.String(), extension)
	if err != nil {
		if errors.Is(err, service.ErrRoomBillStorageUnavailable) {
			apiresponse.Error(c, apiresponse.CodeStorageUnavailable)
			return
		}
		apiresponse.Error(c, apiresponse.CodeImageUploadFailed)
		return
	}

	apiresponse.Success(c, http.StatusCreated, ImageUploadResponse{ImageURL: imageURL})
}

type ImageUploadResponse struct {
	ImageURL string `json:"imageUrl" validate:"required"`
}
