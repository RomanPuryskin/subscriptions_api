package handlers

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/gofrs/uuid"
	"github.com/sub_api/api/errs"
	"github.com/sub_api/internal/models"
	"github.com/sub_api/internal/repository"
	"github.com/sub_api/internal/service"
	"github.com/sub_api/internal/utils"
)

const (
	DEFAULT_PAGE  = 1
	DEFAULT_LIMIT = 10
)

type SubscriptionHandler struct {
	service service.SubscriptionService
}

func NewSubscriptionHandler(s service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		service: s,
	}
}

// CreateSubscription godoc
// @Summary Добавление новой подписки
// @Description Добавляет новую запись о подписке
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body models.RequestCreateSubscription true "Данные подписки"
// @Success 201 {object} models.Subscription
// @Failure 400 {object} errs.ResponceError
// @Failure 500 {object} errs.ResponceError
// @Router /subscriptions [post]
func (sh *SubscriptionHandler) CreateSubscription(c *fiber.Ctx) error {

	var sub models.RequestCreateSubscription

	err := c.BodyParser(&sub)
	if err != nil {
		slog.Error("failed parse subscription", "error", err, "input", sub)
		return c.Status(fiber.StatusBadRequest).JSON(errs.InvalidInputError)
	}

	// используем контекст от fiber для всех операций (он уже правильно настроен)
	ctx := c.Context()

	respSub, err := sh.service.SetSubscription(ctx, &sub)
	if err != nil {
		slog.Error("failed set subscription", "error", err, "input", sub)
		// обработка различных ошибок
		switch {
		case errors.Is(err, utils.NotEnoughFieldsError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.NotEnoughFieldsError)

		case errors.Is(err, utils.PriceValueError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.PriceValueError)

		case errors.Is(err, utils.DateIntervalError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.DateIntervalError)

		case errors.Is(err, utils.InvalidDateError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.InvalidInputDateError)

		default:
			return c.Status(fiber.StatusInternalServerError).JSON(errs.InternalServerError)
		}
	}

	slog.Info("Subscription inserted", "input", &sub, "responce", respSub)
	return c.Status(fiber.StatusCreated).JSON(respSub)
}

// GetSubscription godoc
// @Summary Получение подписки по id
// @Description Получает информацию о подписке по id
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки"
// @Success 200 {object} models.Subscription
// @Failure 400 {object} errs.ResponceError
// @Failure 404 {object} errs.ResponceError
// @Failure 500 {object} errs.ResponceError
// @Router /subscriptions/{id} [get]
func (sh *SubscriptionHandler) GetSubscription(c *fiber.Ctx) error {

	id, err := c.ParamsInt("id")
	if err != nil {
		slog.Error("failed parse ID", "id", id)
		return c.Status(fiber.StatusBadRequest).JSON(errs.InvalidIDError)
	}

	ctx := c.Context()

	respSub, err := sh.service.GetSubscription(ctx, id)
	if err != nil {
		slog.Error("failed get subscription", "error", err, "id", id)
		switch {
		case errors.Is(err, repository.ErrorSubscriptionNotFound):
			return c.Status(fiber.StatusNotFound).JSON(errs.NotFoundSubscriptionError)
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(errs.InternalServerError)
		}
	}

	slog.Info("Successfuly got subscription", "id", id, "respSub", respSub)
	return c.Status(fiber.StatusOK).JSON(respSub)
}

// UpdateSubscription godoc
// @Summary Обновление подписки по id
// @Description Полностью обновляет информацию о подписке по id
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки"
// @Param subscription body models.RequestCreateSubscription true "Данные подписки"
// @Success 200 {object} models.Subscription
// @Failure 400 {object} errs.ResponceError
// @Failure 404 {object} errs.ResponceError
// @Failure 500 {object} errs.ResponceError
// @Router /subscriptions/{id} [put]
func (sh *SubscriptionHandler) UpdateSubscription(c *fiber.Ctx) error {

	id, err := c.ParamsInt("id")
	if err != nil {
		slog.Error("failed parse ID", "id", id)
		return c.Status(fiber.StatusBadRequest).JSON(errs.InvalidIDError)
	}

	var newSub models.RequestCreateSubscription

	err = c.BodyParser(&newSub)
	if err != nil {
		slog.Error("failed parse subscription", "error", err, "id", id, "input", newSub)
		return c.Status(fiber.StatusBadRequest).JSON(errs.InvalidInputError)
	}

	ctx := c.Context()

	updatedSub, err := sh.service.UpdateSubscription(ctx, id, &newSub)
	if err != nil {
		slog.Error("failed update subscription", "error", err, "id", id, "input", newSub)
		// обработка различных ошибок
		switch {
		case errors.Is(err, repository.ErrorSubscriptionNotFound):
			return c.Status(fiber.StatusNotFound).JSON(errs.NotFoundSubscriptionError)

		case errors.Is(err, utils.NotEnoughFieldsError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.NotEnoughFieldsError)

		case errors.Is(err, utils.PriceValueError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.PriceValueError)

		case errors.Is(err, utils.DateIntervalError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.DateIntervalError)

		case errors.Is(err, utils.InvalidDateError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.InvalidInputDateError)

		default:
			return c.Status(fiber.StatusInternalServerError).JSON(errs.InternalServerError)
		}
	}

	slog.Info("Subscription updated", "id", id, "updatedSub", updatedSub)
	return c.Status(fiber.StatusOK).JSON(updatedSub)
}

// DeleteSubscription godoc
// @Summary Удаление подписки по id
// @Description Удаляет информацию о подписке по id
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки"
// @Success 200
// @Failure 400 {object} errs.ResponceError
// @Failure 404 {object} errs.ResponceError
// @Failure 500 {object} errs.ResponceError
// @Router /subscriptions/{id} [delete]
func (sh *SubscriptionHandler) DeleteSubscription(c *fiber.Ctx) error {

	id, err := c.ParamsInt("id")
	if err != nil {
		slog.Error("failed parse ID", "id", id)
		return c.Status(fiber.StatusBadRequest).JSON(errs.InvalidIDError)
	}

	ctx := c.Context()

	err = sh.service.DeleteSubscription(ctx, id)
	if err != nil {
		slog.Error("failed delete subscription", "error", err, "id", id)
		switch {
		case errors.Is(err, repository.ErrorSubscriptionNotFound):
			return c.Status(fiber.StatusNotFound).JSON(errs.NotFoundSubscriptionError)
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(errs.InternalServerError)
		}
	}

	slog.Info("Successfuly deleted subscription", "id", id)
	return c.SendStatus(fiber.StatusOK)
}

// GetAllSubscriptions godoc
// @Summary Список подписок
// @Description Возвращает список подписок с пагинацией
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param page query int false "Номер страницы" default(1)
// @Param limit query int false "Лимит на странице" default(10)
// @Success 200 {array} models.Subscription
// @Failure 500 {object} errs.ResponceError
// @Router /subscriptions [get]
func (sh *SubscriptionHandler) GetAllSubscriptions(c *fiber.Ctx) error {

	// получаем параметры пагинации
	page := c.QueryInt("page")
	limit := c.QueryInt("limit")

	page = max(page, DEFAULT_PAGE)
	limit = max(limit, DEFAULT_LIMIT)

	ctx := c.Context()
	subs, err := sh.service.GetAllSubscriptions(ctx, page, limit)
	if err != nil {
		slog.Error("failed get all subscriptions", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(errs.InternalServerError)
	}

	slog.Info("Successfuly got all subscriptions", "limit", limit, "page", page)
	return c.Status(fiber.StatusOK).JSON(subs)
}

// GetTotalPriceInPeriod godoc
// @Summary Суммарная стоимость подписок у пользователей с фильтрацией за период
// @Description Возвращает суммарную стоимость подписок у пользователей за период с фильтрацией по user_id или service_name
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param start_date query string true "Начало периода" example:01-2006
// @Param end_date query string true "Конец периода" example:01-2006
// @Param user_id query string false "Id пользователя" example:60601fee-2bf1-4721-ae6f-7636e79a0cba
// @Param service_name query string false "название сервиса"
// @Success 200 {integer} int "суммарная стоимость"
// @Failure 400 {object} errs.ResponceError
// @Failure 500 {object} errs.ResponceError
// @Router /subscriptions/total [get]
func (sh *SubscriptionHandler) GetTotalPriceInPeriod(c *fiber.Ctx) error {

	// получаем параметры пагинации
	page := c.QueryInt("page")
	limit := c.QueryInt("limit")

	page = max(page, DEFAULT_PAGE)
	limit = max(limit, DEFAULT_LIMIT)

	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	userID := c.Query("user_id")
	service := c.Query("service")

	// проверка корректности userID не наша задача, так что считаем что передается существущий
	var userUUID uuid.UUID
	if userID != "" {
		userUUID, _ = uuid.FromString(userID)
	}

	filter := &models.FilterTotalPriceInPeriod{
		StartDate:   startDate,
		EndDate:     endDate,
		UserID:      userUUID,
		ServiceName: service,
	}

	err := utils.ValidateFilterTotalPriceInPeriod(filter)
	if err != nil {
		slog.Error("failed parse parametrs", "error", err, "queryParams", filter)
		switch {
		case errors.Is(err, utils.EmptyDateError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.EmptyDateForPeriodError)
		case errors.Is(err, utils.InvalidDateError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.InvalidInputDateError)
		case errors.Is(err, utils.DateIntervalError):
			return c.Status(fiber.StatusBadRequest).JSON(errs.DateIntervalError)
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(errs.InternalServerError)
		}
	}

	ctx := c.Context()

	total, err := sh.service.GetTotalPriceInPeriod(ctx, filter, page, limit)
	if err != nil {
		slog.Error("failed get total sum", "error", err, "queryParams", filter, "page", page, "limit", limit)
		return c.Status(fiber.StatusInternalServerError).JSON(errs.InternalServerError)
	}

	slog.Info("Successfuly got total price", "parametrs", filter, "page", page, "limit", limit)
	return c.Status(fiber.StatusOK).JSON(total)
}
