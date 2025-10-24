package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/gofrs/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sub_api/internal/models"
	"github.com/sub_api/internal/utils"
)

var (
	ErrorSubscriptionNotFound = errors.New("subscription with this ID not found")
)

type SubscriptionRepository interface {
	CreateSubscription(ctx context.Context, sub *models.RequestCreateSubscription) (*models.Subscription, error)
	GetSubscription(ctx context.Context, id int) (*models.Subscription, error)
	UpdateSubscription(ctx context.Context, id int, sub *models.RequestCreateSubscription) (*models.Subscription, error)
	DeleteSubscription(ctx context.Context, id int) error
	GetAllSubscriptions(ctx context.Context, limit int, offset int) ([]*models.Subscription, error)
	GetTotalPriceInPeriod(ctx context.Context, filter *models.FilterTotalPriceInPeriod, limit int, offset int) (int, error)
}

type PostgresRepository struct {
	Db *pgx.Conn
	sq squirrel.StatementBuilderType
}

func NewPostgresRepository(db *pgx.Conn) *PostgresRepository {
	return &PostgresRepository{
		Db: db,
		sq: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (rp *PostgresRepository) CreateSubscription(ctx context.Context, sub *models.RequestCreateSubscription) (*models.Subscription, error) {

	tx, err := rp.Db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("[CreateSubscription | begin tx]: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	// вставим данные о сервисе (если сервис с таким названием есть, то цена перезапишется)
	currentService := &models.Service{
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
	}

	service_id, err := rp.insertService(ctx, tx, currentService)
	if err != nil {
		return nil, fmt.Errorf("[CreateSubscription | insert service]: %w", err)
	}

	// вставим данные о подписке и вернем ее Id
	sub_id, err := rp.insertSubscription(ctx, tx, sub, service_id)
	if err != nil {
		return nil, fmt.Errorf("[CreateSubscription | insert subscribtion]: %w", err)
	}

	// сформируем стуктуру подписки для ее возврата при успехе
	subResponse := &models.Subscription{
		ID:        sub_id,
		Service:   *currentService,
		UserID:    sub.UserID,
		StartDate: sub.StartDate,
		EndDate:   sub.EndDate,
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("[CreateSubscription | commit tx]: %w", err)
	}

	return subResponse, nil
}

func (rp *PostgresRepository) GetSubscription(ctx context.Context, id int) (*models.Subscription, error) {

	var respSub models.Subscription

	var startDate time.Time
	var endDate *time.Time

	query := rp.sq.Select(
		"s.subscription_id",
		"sv.service_name",
		"sv.price",
		"s.user_id",
		"s.start_date",
		"s.end_date",
	).
		From("subscriptions s").
		Join("services sv ON s.service_id = sv.service_id").
		Where(squirrel.Eq{"s.subscription_id": id})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("[GetSubscription | build query]: %w", err)
	}

	row := rp.Db.QueryRow(ctx, sql, args...)

	err = row.Scan(&respSub.ID, &respSub.Service.ServiceName, &respSub.Service.Price, &respSub.UserID, &startDate, &endDate)
	if err != nil {
		// если подписка не найдена
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("[GetSubscription | get sub]: %w", ErrorSubscriptionNotFound)
		}

		return nil, fmt.Errorf("[GetSubscription | get sub]: %w", err)
	}

	// переведем даты из time.Time в string и *string
	var endDateStr string
	if endDate != nil {
		endDateStr = endDate.Format("01-2006")
	}
	respSub.StartDate = startDate.Format("01-2006")
	respSub.EndDate = &endDateStr

	return &respSub, nil
}

func (rp *PostgresRepository) UpdateSubscription(ctx context.Context, id int, sub *models.RequestCreateSubscription) (*models.Subscription, error) {

	tx, err := rp.Db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("[UpdateSubscription | begin tx]: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	// сначала обновим данные сервиса (или создадим новый если его не было)
	// вставим сервис и вернем его id
	currentService := &models.Service{
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
	}

	service_id, err := rp.insertService(ctx, tx, currentService)
	if err != nil {
		return nil, fmt.Errorf("[UpdateSubscription | insert service]: %w", err)
	}

	updatedSub, err := rp.updateSubscriptionByID(ctx, tx, id, service_id, sub)
	if err != nil {
		return nil, fmt.Errorf("[UpdateSubscription | update]: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("[UpdateSubscription | commit tx]: %w", err)
	}

	updatedSub.Service = *currentService
	return updatedSub, nil
}

func (rp *PostgresRepository) DeleteSubscription(ctx context.Context, id int) error {

	query := rp.sq.Delete("subscriptions").
		Where(squirrel.Eq{"subscription_id": id})

	sql, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("[DeleteSubscription | build query]: %w", err)

	}

	res, err := rp.Db.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("[DeleteSubscription | exec delete]: %w", err)
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("[DeleteSubscription | exec delete]: %w", ErrorSubscriptionNotFound)
	}

	return nil
}

func (rp *PostgresRepository) GetAllSubscriptions(ctx context.Context, limit int, offset int) ([]*models.Subscription, error) {

	subs := make([]*models.Subscription, 0)

	tx, err := rp.Db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("[GetAllSubscriptions | begin tx]: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	query := rp.sq.Select(
		"s.subscription_id",
		"sv.service_name",
		"sv.price",
		"s.user_id",
		"s.start_date",
		"s.end_date",
	).From("subscriptions s").
		Join("services sv ON s.service_id = sv.service_id").
		Limit(uint64(limit)).
		Offset(uint64(offset))

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("[GetAllSubscriptions | build query]: %w", err)
	}

	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("[GetAllSubscriptions | query exec]: %w", err)
	}

	for rows.Next() {
		var curSub models.Subscription
		var startDate time.Time
		var endDate *time.Time

		rows.Scan(&curSub.ID, &curSub.Service.ServiceName, &curSub.Service.Price, &curSub.UserID, &startDate, &endDate)
		if err != nil {
			return nil, fmt.Errorf("[GetAllSubscriptions | exec get sub]: %w", err)
		}

		// переведем даты из time.Time в string и *string
		var endDateStr string
		if endDate != nil {
			endDateStr = endDate.Format("01-2006")
		}
		curSub.StartDate = startDate.Format("01-2006")
		curSub.EndDate = &endDateStr

		subs = append(subs, &curSub)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("[GetAllSubscriptions | commit tx]: %w", err)
	}
	return subs, nil
}

func (rp *PostgresRepository) GetTotalPriceInPeriod(ctx context.Context, filter *models.FilterTotalPriceInPeriod, limit int, offset int) (int, error) {

	tx, err := rp.Db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("[GetTotalPriceInPeriod | begin tx]: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	totalPrice := 0

	query := rp.sq.Select(
		"s.subscription_id",
		"sv.price",
		"s.start_date",
		"s.end_date",
	).From("subscriptions s").
		Join("services sv ON s.service_id = sv.service_id").
		Limit(uint64(limit)).
		Offset(uint64(offset))

	// применим фильтры
	if filter.ServiceName != "" {
		query = query.Where(squirrel.Eq{"sv.service_name": filter.ServiceName})
	}

	if filter.UserID != uuid.Nil {
		query = query.Where(squirrel.Eq{"s.user_id": filter.UserID})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return 0, fmt.Errorf("[GetTotalPriceInPeriod | build query]: %w", err)
	}

	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return 0, fmt.Errorf("[GetTotalPriceInPeriod | query exec]: %w", err)
	}

	for rows.Next() {
		var id int
		var price int
		var startDate time.Time
		var endDate *time.Time

		err := rows.Scan(&id, &price, &startDate, &endDate)
		if err != nil {
			return 0, fmt.Errorf("[GetTotalPriceInPeriod | exec get]: %w", err)
		}

		totalPrice += utils.CalculatePriceOfItemWithFilter(startDate, endDate, price, filter)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return 0, fmt.Errorf("[GetTotalPriceInPeriod | commit tx]: %w", err)
	}

	return totalPrice, nil
}

// --------------- Вспомогательные методы
func (rp *PostgresRepository) insertService(ctx context.Context, tx pgx.Tx, s *models.Service) (int, error) {

	query := rp.sq.Insert("services").
		Columns("service_name", "price").
		Values(s.ServiceName, s.Price).
		Suffix("ON CONFLICT (service_name) DO UPDATE SET price = EXCLUDED.price RETURNING service_id")

	sql, args, err := query.ToSql()
	if err != nil {
		return -1, fmt.Errorf("[insertService | build query]: %w", err)
	}

	var service_id int

	row := tx.QueryRow(ctx, sql, args...)
	err = row.Scan(&service_id)
	if err != nil {
		return -1, fmt.Errorf("[insertService | scan id]: %w", err)
	}

	return service_id, nil
}

func (rp *PostgresRepository) insertSubscription(ctx context.Context, tx pgx.Tx, s *models.RequestCreateSubscription, serviceID int) (int, error) {

	// так как валидатор пропустил эти даты, значит они корректны и можно пропустить ошибку
	startParse, _ := time.Parse("01-2006", s.StartDate)

	var endParse *time.Time
	if s.EndDate != nil {
		endParsed, _ := time.Parse("01-2006", *s.EndDate)
		endParse = &endParsed
	}

	query := rp.sq.Insert("subscriptions").
		Columns("service_id", "user_id", "start_date", "end_date").
		Values(serviceID, s.UserID, startParse, endParse).
		Suffix("RETURNING subscription_id")

	sql, args, err := query.ToSql()
	if err != nil {
		return -1, fmt.Errorf("[insertSubscription | build query]: %w", err)
	}

	var sub_id int

	row := tx.QueryRow(ctx, sql, args...)
	err = row.Scan(&sub_id)
	if err != nil {
		return -1, fmt.Errorf("[insertSubscription | scan id]: %w", err)
	}

	return sub_id, nil
}

func (rp *PostgresRepository) updateSubscriptionByID(ctx context.Context, tx pgx.Tx, subID int, serviceID int, newSub *models.RequestCreateSubscription) (*models.Subscription, error) {

	// так как валидатор пропустил эти даты, значит они корректны и можно пропустить ошибку
	startParse, _ := time.Parse("01-2006", newSub.StartDate)

	var endParse *time.Time
	if newSub.EndDate != nil {
		endParsed, _ := time.Parse("01-2006", *newSub.EndDate)
		endParse = &endParsed
	}

	// обновление данных в таблице подписок
	query := rp.sq.Update("subscriptions").
		Set("service_id", serviceID).
		Set("user_id", newSub.UserID).
		Set("start_date", startParse).
		Set("end_date", endParse).
		Where(squirrel.Eq{"subscription_id": subID})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("[updateSubscriptionByID | build query]: %w", err)
	}

	res, err := tx.Exec(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("[updateSubscriptionByID|exec update] %w", err)
	}

	if res.RowsAffected() == 0 {
		return nil, fmt.Errorf("[updateSubscriptionByID|exec update] %w", ErrorSubscriptionNotFound)
	}

	return &models.Subscription{
		ID:        subID,
		UserID:    newSub.UserID,
		StartDate: newSub.StartDate,
		EndDate:   newSub.EndDate,
	}, nil
}
