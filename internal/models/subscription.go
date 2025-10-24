package models

import (
	"github.com/gofrs/uuid"
)

// Subscription описывает запись о подписке
// @Description Модель подписки
type Subscription struct {
	ID        int       `json:"id"`
	Service   Service   `json:"service"`
	UserID    uuid.UUID `json:"user_id"`
	StartDate string    `json:"start_date" example:"01-2001"`
	EndDate   *string   `json:"end_date,omitempty" example:"01-2001"`
}

// RequestCreateSubscription описывает запрос на создание подписки
// @Description Модель запроса на создание подписки
type RequestCreateSubscription struct {
	ServiceName string    `json:"service_name" validate:"required"`
	Price       int       `json:"price" validate:"required"`
	UserID      uuid.UUID `json:"user_id" validate:"required"`
	StartDate   string    `json:"start_date" validate:"required" example:"01-2001"`
	EndDate     *string   `json:"end_date,omitempty" example:"01-2001"`
}
