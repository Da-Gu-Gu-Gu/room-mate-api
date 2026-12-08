package dto

import (
	"time"

	"github.com/google/uuid"
)

type ThemeRequest struct {
	PrimaryColor     string  `json:"primaryColor" binding:"required"`
	SecondaryColor   string  `json:"secondaryColor" binding:"required"`
	BackgroundColor  string  `json:"backgroundColor" binding:"required"`
	BackgroundImgUrl *string `json:"backgroundImgUrl" extensions:"x-nullable"`
}

type ThemeResponse struct {
	PrimaryColor    string    `json:"primaryColor"`
	SecondaryColor  string    `json:"secondaryColor"`
	BackgroundColor string    `json:"backgroundColor"`
	BackgroundImage *string   `json:"backgroundImage,omitempty" extensions:"x-nullable"`
	CreatedAt       time.Time `json:"createdAt,omitempty" format:"date-time"`
	UpdatedAt       time.Time `json:"updatedAt,omitempty" format:"date-time"`
}

type UserThemeRequest struct {
	ThemeID uuid.UUID `json:"themeId" binding:"required" format:"uuid"`
}

type UserThemeResponse struct {
	Theme     ThemeResponse `json:"theme"`
	CreatedAt time.Time     `json:"createdAt" format:"date-time"`
	UpdatedAt time.Time     `json:"updatedAt" format:"date-time"`
}

type UpdateThemeRequest struct {
	PrimaryColor     *string `json:"primaryColor" extensions:"x-nullable"`
	SecondaryColor   *string `json:"secondaryColor" extensions:"x-nullable"`
	BackgroundColor  *string `json:"backgroundColor" extensions:"x-nullable"`
	BackgroundImgUrl *string `json:"backgroundImgUrl" extensions:"x-nullable"`
}
