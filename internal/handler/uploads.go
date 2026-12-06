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
func (h *UploadHandler) UploadImage(c *gin.Context) {
	if _, ok := currentUserID(c); !ok {
		apiresponse.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImageUploadSize+(1<<20))
	fileHeader, err := c.FormFile("image")
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "image file is required")
		return
	}
	if fileHeader.Size > maxImageUploadSize {
		apiresponse.Error(c, http.StatusRequestEntityTooLarge, "image must be 5 MB or smaller")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "unable to read image")
		return
	}
	defer file.Close()

	imageBytes, err := io.ReadAll(io.LimitReader(file, maxImageUploadSize+1))
	if err != nil || len(imageBytes) > maxImageUploadSize {
		apiresponse.Error(c, http.StatusRequestEntityTooLarge, "image must be 5 MB or smaller")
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
		apiresponse.Error(c, http.StatusBadRequest, "only JPEG, PNG, and WebP images are allowed")
		return
	}

	imageURL, err := h.uploadService.UploadImage(imageBytes, detected.String(), extension)
	if err != nil {
		if errors.Is(err, service.ErrRoomBillStorageUnavailable) {
			apiresponse.Error(c, http.StatusServiceUnavailable, "image storage is not configured")
			return
		}
		apiresponse.Error(c, http.StatusInternalServerError, "unable to upload image")
		return
	}

	apiresponse.Success(c, http.StatusCreated, gin.H{"imageUrl": imageURL})
}
