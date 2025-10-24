package models

// Service описывает запись о сервисе
// @Description Модель сервиса
type Service struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
}
