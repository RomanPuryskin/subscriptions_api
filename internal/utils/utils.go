package utils

import (
	"time"

	"github.com/sub_api/internal/models"
)

func GetOffsetToGetSubscriptions(limit, page int) int {
	return (page - 1) * limit
}

func CalculatePriceOfItemWithFilter(startDate time.Time, endDate *time.Time, price int, filter *models.FilterTotalPriceInPeriod) int {

	// для начала нужно узнать, подходит ли подписка во временной интервал
	startPeriod, _ := time.Parse("01-2006", filter.StartDate)
	endPeriod, _ := time.Parse("01-2006", filter.EndDate)

	// если endDate null и startDate подписки > endParse, то подписка нас не интересует
	if endDate == nil {
		if startDate.After(endPeriod) {
			return 0
		} else {
			// если endDate null, то нам нужно посчитать колмчество месяцев между max(startDate и startPeriod) и endPeriod
			if startDate.Before(startPeriod) {
				return MonthInDatesInterval(startPeriod, endPeriod) * price
			} else {
				return MonthInDatesInterval(startDate, endPeriod) * price
			}
		}
	}

	// случай, когда endDate у конкретной подписки задан (имеем 2 полноценных интервала)

	// исключим случаи, когда два интервала не пересекаются
	if startPeriod.After(*endDate) || startDate.After(endPeriod) {
		return 0
	}

	// когда интервалы пересекаются
	// найдем количество месяцев между max(startDate , startPeriod) и min(endDate , endPeriod)
	var startBoard time.Time
	var endBoard time.Time

	if startDate.After(startPeriod) {
		startBoard = startDate
	} else {
		startBoard = startPeriod
	}

	if endDate.Before(endPeriod) {
		endBoard = *endDate
	} else {
		endBoard = endPeriod
	}

	return MonthInDatesInterval(startBoard, endBoard) * price
}

func MonthInDatesInterval(start, end time.Time) int {
	start = time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, start.Location())
	end = time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, end.Location())

	months := 0
	for start.Before(end) {
		start = start.AddDate(0, 1, 0)
		months++
	}

	return months
}
