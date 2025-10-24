package service

import (
	"context"
	"fmt"

	"github.com/sub_api/internal/models"
	"github.com/sub_api/internal/repository"
	"github.com/sub_api/internal/utils"
)

//go:generate mockgen -source=subscription.go -destination=service_mock/subscription.go -package=servicemock
type SubscriptionService interface {
	SetSubscription(ctx context.Context, s *models.RequestCreateSubscription) (*models.Subscription, error)
	GetSubscription(ctx context.Context, id int) (*models.Subscription, error)
	UpdateSubscription(ctx context.Context, id int, sub *models.RequestCreateSubscription) (*models.Subscription, error)
	DeleteSubscription(ctx context.Context, id int) error
	GetAllSubscriptions(ctx context.Context, page int, limit int) ([]*models.Subscription, error)
	GetTotalPriceInPeriod(ctx context.Context, filter *models.FilterTotalPriceInPeriod, page int, limit int) (int, error)
}

type subscriptionService struct {
	Repo repository.SubscriptionRepository
}

func NewSubscriptionService(r repository.SubscriptionRepository) *subscriptionService {
	return &subscriptionService{
		Repo: r,
	}
}

func (s *subscriptionService) SetSubscription(ctx context.Context, sub *models.RequestCreateSubscription) (*models.Subscription, error) {

	// валидация данных
	err := utils.ValidateSubscription(sub)
	if err != nil {
		return nil, fmt.Errorf("[SetSubscription | validate]: %w", err)
	}

	// запрос к репозиторию(БД)
	repSub, err := s.Repo.CreateSubscription(ctx, sub)
	if err != nil {
		return nil, fmt.Errorf("[SetSubscription | request to DB]: %w", err)
	}

	return repSub, nil
}

func (s *subscriptionService) GetSubscription(ctx context.Context, id int) (*models.Subscription, error) {

	respSub, err := s.Repo.GetSubscription(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("[GetSubscription | request to DB]: %w", err)
	}
	return respSub, nil
}

func (s *subscriptionService) UpdateSubscription(ctx context.Context, id int, sub *models.RequestCreateSubscription) (*models.Subscription, error) {

	// валидация данных
	err := utils.ValidateSubscription(sub)
	if err != nil {
		return nil, fmt.Errorf("[UpdateSubscription | validate]: %w", err)
	}

	// запрос к репозиторию(БД)
	updatedSub, err := s.Repo.UpdateSubscription(ctx, id, sub)
	if err != nil {
		return nil, fmt.Errorf("[UpdateSubscription | request to DB]: %w", err)
	}

	return updatedSub, nil
}

func (s *subscriptionService) DeleteSubscription(ctx context.Context, id int) error {

	err := s.Repo.DeleteSubscription(ctx, id)
	if err != nil {
		return fmt.Errorf("[DeleteSubscription | request to DB]: %w", err)
	}
	return nil
}

func (s *subscriptionService) GetAllSubscriptions(ctx context.Context, page int, limit int) ([]*models.Subscription, error) {

	//получим offset для отображения страницы
	offset := utils.GetOffsetToGetSubscriptions(limit, page)

	subs, err := s.Repo.GetAllSubscriptions(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("[GetAllSubscriptions | request to DB]: %w", err)
	}
	return subs, nil
}

func (s *subscriptionService) GetTotalPriceInPeriod(ctx context.Context, filter *models.FilterTotalPriceInPeriod, page int, limit int) (int, error) {

	//получим offset для отображения страницы
	offset := utils.GetOffsetToGetSubscriptions(limit, page)

	total, err := s.Repo.GetTotalPriceInPeriod(ctx, filter, limit, offset)
	if err != nil {
		return 0, fmt.Errorf("[GetAllSubscriptions | request to DB]: %w", err)
	}
	return total, nil
}
