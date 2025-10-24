package models

import "github.com/gofrs/uuid"

type FilterTotalPriceInPeriod struct {
	StartDate   string
	EndDate     string
	UserID      uuid.UUID
	ServiceName string
}
