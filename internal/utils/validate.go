package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/sub_api/internal/models"
)

var (
	NotEnoughFieldsError = errors.New("not all nessecary fileds filled")
	PriceValueError      = errors.New("wrong price value")
	DateIntervalError    = errors.New("endDate befor startDate")
	InvalidDateError     = errors.New("invald input date")
	EmptyDateError       = errors.New("date must be not empty")
)

func ValidateSubscription(sub *models.RequestCreateSubscription) error {

	validator := validator.New()
	err := validator.Struct(sub)
	if err != nil {
		return fmt.Errorf("[ValidateSubscription]: %w", NotEnoughFieldsError)
	}

	if sub.Price < 0 || sub.Price > 999999 {
		return fmt.Errorf("[ValidateSubscription]: %w", PriceValueError)
	}

	startParse, err := time.Parse("01-2006", sub.StartDate)
	if err != nil {
		return fmt.Errorf("[ValidateSubscription]: %w", InvalidDateError)
	}

	if sub.EndDate != nil {
		endParse, err := time.Parse("01-2006", *sub.EndDate)
		if err != nil {
			return fmt.Errorf("[ValidateSubscription]: %w", InvalidDateError)
		}

		if endParse.Before(startParse) {
			return fmt.Errorf("[ValidateSubscription]: %w", DateIntervalError)
		}
	}
	return nil
}

func ValidateFilterTotalPriceInPeriod(f *models.FilterTotalPriceInPeriod) error {

	// проверка что заданы обязательные параметры (даты начала и конца периода)
	if f.StartDate == "" || f.EndDate == "" {
		return fmt.Errorf("[ValidateFilterTotalPriceInPeriod]: %w", EmptyDateError)
	}

	// проверка корректности дат
	startParse, err := time.Parse("01-2006", f.StartDate)
	if err != nil {
		return fmt.Errorf("[ValidateFilterTotalPriceInPeriod]: %w", InvalidDateError)
	}

	endParse, err := time.Parse("01-2006", f.EndDate)
	if err != nil {
		return fmt.Errorf("[ValidateFilterTotalPriceInPeriod]: %w", InvalidDateError)
	}

	if endParse.Before(startParse) {
		return fmt.Errorf("[ValidateFilterTotalPriceInPeriod]: %w", DateIntervalError)
	}
	return nil
}
