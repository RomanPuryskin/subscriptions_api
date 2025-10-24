package errs

// ResponceError модель возвращаемой ошибки
// @Description Модель описывает возвращаемую ошибку: краткое сообщение
type ResponceError struct {
	Msg string `json:"msg"`
}

var (
	InternalServerError = ResponceError{
		Msg: "server database error",
	}

	InvalidInputError = ResponceError{
		Msg: "invalid subscription input",
	}

	InvalidInputDateError = ResponceError{
		Msg: "invald input date",
	}

	NotEnoughFieldsError = ResponceError{
		Msg: "not all nessecary fileds filled",
	}

	PriceValueError = ResponceError{
		Msg: "wrong price value",
	}

	DateIntervalError = ResponceError{
		Msg: "endDate before startDate",
	}

	InvalidIDError = ResponceError{
		Msg: "invalid id input",
	}

	NotFoundSubscriptionError = ResponceError{
		Msg: "subscription with this ID not found",
	}

	EmptyDateForPeriodError = ResponceError{
		Msg: "date for period filter must be not empty",
	}
)
