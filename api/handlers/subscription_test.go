package handlers

import (
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofrs/uuid"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/sub_api/internal/models"
	"github.com/sub_api/internal/repository"
	servicemock "github.com/sub_api/internal/service/service_mock"
	"github.com/sub_api/internal/utils"
)

func TestHandler_CreateSubscription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := servicemock.NewMockSubscriptionService(ctrl)
	subHandler := NewSubscriptionHandler(mockService)

	app := fiber.New()
	app.Post("/subscriptions", subHandler.CreateSubscription)

	tests := []struct {
		Name           string
		RequestBody    string
		ExpectedStatus int
		ExpectedBody   string
		MockSetup      func(ms *servicemock.MockSubscriptionService)
	}{
		{
			Name:           "Error_invalid_input",
			RequestBody:    "invalid input",
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "invalid subscription input"}`,
			MockSetup:      nil,
		},
		{
			Name: "Error_not_enough_fileds",
			RequestBody: `{
				"service_name": "Yandex",
				"price": 800
			}`,
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "not all nessecary fileds filled"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().SetSubscription(gomock.Any(), gomock.Any()).Return(nil, utils.NotEnoughFieldsError)
			},
		},
		{
			Name: "Error_wrong_price",
			RequestBody: `{
				"service_name": "Yandex Plus",
				"price": -400,
				"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				"start_date": "07-2025"
			}`,
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "wrong price value"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().SetSubscription(gomock.Any(), gomock.Any()).Return(nil, utils.PriceValueError)
			},
		},
		{
			Name: "Error_invald_input_date",
			RequestBody: `{
				"service_name": "Yandex Plus",
				"price": 400,
				"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				"start_date": "17-2025"
			}`,
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "invald input date"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().SetSubscription(gomock.Any(), gomock.Any()).Return(nil, utils.InvalidDateError)
			},
		},
		{
			Name: "Error_endDate_befor_startDate",
			RequestBody: `{
				"service_name": "Yandex Plus",
				"price": 400,
				"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				"start_date": "06-2025",
				"end_date": "03-2025"
			}`,
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "endDate befor startDate"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().SetSubscription(gomock.Any(), gomock.Any()).Return(nil, utils.DateIntervalError)
			},
		},
		{
			Name: "Success_created",
			RequestBody: `{
				"service_name": "Yandex Plus",
				"price": 400,
				"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				"start_date": "03-2025",
				"end_date": "06-2025"
			}`,
			ExpectedStatus: 201,
			ExpectedBody: `{
			"id": 1,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {

				// представим uuid в виде строки:
				readyUUID, err := uuid.FromString("60601fee-2bf1-4721-ae6f-7636e79a0cba")
				if err != nil {
					t.Fatal(err)
				}

				endDate := "06-2025"

				service := &models.Service{
					ServiceName: "Yandex Plus",
					Price:       400,
				}

				ms.EXPECT().SetSubscription(gomock.Any(), gomock.Any()).Return(&models.Subscription{
					ID:        1,
					Service:   *service,
					UserID:    readyUUID,
					StartDate: "03-2025",
					EndDate:   &endDate,
				}, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {

			req := httptest.NewRequest("POST", "/subscriptions", strings.NewReader(tt.RequestBody))
			req.Header.Set("Content-Type", "application/json")

			if tt.MockSetup != nil {
				tt.MockSetup(mockService)
			}

			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			assert.Equal(t, tt.ExpectedStatus, resp.StatusCode)

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			assert.JSONEq(t, tt.ExpectedBody, string(body))
		})
	}
}

func TestHandler_GetSubscription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := servicemock.NewMockSubscriptionService(ctrl)
	subHandler := NewSubscriptionHandler(mockService)

	app := fiber.New()
	app.Get("/subscriptions/:id", subHandler.GetSubscription)

	tests := []struct {
		Name           string
		RequestID      int
		ExpectedStatus int
		ExpectedBody   string
		MockSetup      func(ms *servicemock.MockSubscriptionService)
	}{
		{
			Name:           "Error_subscription_not_found",
			RequestID:      100,
			ExpectedStatus: 404,
			ExpectedBody:   `{"msg": "subscription with this ID not found"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().GetSubscription(gomock.Any(), 100).Return(nil, repository.ErrorSubscriptionNotFound)
			},
		},
		{
			Name:           "Success_found_request",
			RequestID:      1,
			ExpectedStatus: 200,
			ExpectedBody: `{
			"id": 1,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {

				// представим uuid в виде строки:
				readyUUID, err := uuid.FromString("60601fee-2bf1-4721-ae6f-7636e79a0cba")
				if err != nil {
					t.Fatal(err)
				}

				endDate := "06-2025"

				service := &models.Service{
					ServiceName: "Yandex Plus",
					Price:       400,
				}

				ms.EXPECT().GetSubscription(gomock.Any(), 1).Return(&models.Subscription{
					ID:        1,
					Service:   *service,
					UserID:    readyUUID,
					StartDate: "03-2025",
					EndDate:   &endDate,
				}, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {

			req := httptest.NewRequest("GET", fmt.Sprintf("/subscriptions/%v", tt.RequestID), nil)
			req.Header.Set("Content-Type", "application/json")

			if tt.MockSetup != nil {
				tt.MockSetup(mockService)
			}

			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			assert.Equal(t, tt.ExpectedStatus, resp.StatusCode)

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			assert.JSONEq(t, tt.ExpectedBody, string(body))
		})
	}
}

func TestHandler_DeleteSubscription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := servicemock.NewMockSubscriptionService(ctrl)
	subHandler := NewSubscriptionHandler(mockService)

	app := fiber.New()
	app.Delete("/subscriptions/:id", subHandler.DeleteSubscription)

	msg := `{"msg": "subscription with this ID not found"}`

	tests := []struct {
		Name           string
		RequestID      int
		ExpectedStatus int
		ExpectedBody   *string
		MockSetup      func(ms *servicemock.MockSubscriptionService)
	}{
		{
			Name:           "Error_not_found_subscription",
			RequestID:      100,
			ExpectedStatus: 404,
			ExpectedBody:   &msg,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().DeleteSubscription(gomock.Any(), 100).Return(repository.ErrorSubscriptionNotFound)
			},
		},
		{
			Name:           "Success_delete_subscription",
			RequestID:      1,
			ExpectedStatus: 200,
			ExpectedBody:   nil,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().DeleteSubscription(gomock.Any(), 1).Return(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {

			req := httptest.NewRequest("DELETE", fmt.Sprintf("/subscriptions/%v", tt.RequestID), nil)
			req.Header.Set("Content-Type", "application/json")

			if tt.MockSetup != nil {
				tt.MockSetup(mockService)
			}

			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			assert.Equal(t, tt.ExpectedStatus, resp.StatusCode)

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			if tt.ExpectedBody != nil {
				assert.JSONEq(t, *tt.ExpectedBody, string(body))
			}
		})
	}
}

func TestHandler_UpdateSubscription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := servicemock.NewMockSubscriptionService(ctrl)
	subHandler := NewSubscriptionHandler(mockService)

	app := fiber.New()
	app.Put("/subscriptions/:id", subHandler.UpdateSubscription)

	tests := []struct {
		Name           string
		RequestID      int
		RequestBody    string
		ExpectedStatus int
		ExpectedBody   string
		MockSetup      func(ms *servicemock.MockSubscriptionService)
	}{
		{
			Name:           "Error_invalid_input",
			RequestBody:    "invalid input",
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "invalid subscription input"}`,
			MockSetup:      nil,
		},
		{
			Name:      "Error_not_enough_fileds",
			RequestID: 1,
			RequestBody: `{
				"service_name": "Yandex",
				"price": 800
			}`,
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "not all nessecary fileds filled"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().UpdateSubscription(gomock.Any(), 1, gomock.Any()).Return(nil, utils.NotEnoughFieldsError)
			},
		},
		{
			Name:      "Error_wrong_price",
			RequestID: 1,
			RequestBody: `{
				"service_name": "Yandex Plus",
				"price": -400,
				"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				"start_date": "07-2025"
			}`,
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "wrong price value"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().UpdateSubscription(gomock.Any(), 1, gomock.Any()).Return(nil, utils.PriceValueError)
			},
		},
		{
			Name:      "Error_invald_input_date",
			RequestID: 1,
			RequestBody: `{
				"service_name": "Yandex Plus",
				"price": 400,
				"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				"start_date": "17-2025"
			}`,
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "invald input date"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().UpdateSubscription(gomock.Any(), 1, gomock.Any()).Return(nil, utils.InvalidDateError)
			},
		},
		{
			Name:      "Error_endDate_befor_startDate",
			RequestID: 1,
			RequestBody: `{
				"service_name": "Yandex Plus",
				"price": 400,
				"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				"start_date": "06-2025",
				"end_date": "03-2025"
			}`,
			ExpectedStatus: 400,
			ExpectedBody:   `{"msg": "endDate befor startDate"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().UpdateSubscription(gomock.Any(), 1, gomock.Any()).Return(nil, utils.DateIntervalError)
			},
		},
		{
			Name:      "Error_not_found_subscription",
			RequestID: 100,
			RequestBody: `{
				"service_name": "Yandex Plus",
				"price": 400,
				"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				"start_date": "03-2025",
				"end_date": "06-2025"
			}`,
			ExpectedStatus: 404,
			ExpectedBody:   `{"msg": "subscription with this ID not found"}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				ms.EXPECT().UpdateSubscription(gomock.Any(), 100, gomock.Any()).Return(nil, repository.ErrorSubscriptionNotFound)
			},
		},
		{
			Name:      "Success_update_subscription",
			RequestID: 1,
			RequestBody: `{
				"service_name": "Yandex Plus",
				"price": 400,
				"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				"start_date": "03-2025",
				"end_date": "06-2025"
			}`,
			ExpectedStatus: 200,
			ExpectedBody: `{
			"id": 1,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			}`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {

				// представим uuid в виде строки:
				readyUUID, err := uuid.FromString("60601fee-2bf1-4721-ae6f-7636e79a0cba")
				if err != nil {
					t.Fatal(err)
				}

				endDate := "06-2025"

				service := &models.Service{
					ServiceName: "Yandex Plus",
					Price:       400,
				}

				ms.EXPECT().UpdateSubscription(gomock.Any(), 1, gomock.Any()).Return(&models.Subscription{
					ID:        1,
					Service:   *service,
					UserID:    readyUUID,
					StartDate: "03-2025",
					EndDate:   &endDate,
				}, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {

			req := httptest.NewRequest("PUT", fmt.Sprintf("/subscriptions/%v", tt.RequestID), strings.NewReader(tt.RequestBody))
			req.Header.Set("Content-Type", "application/json")

			if tt.MockSetup != nil {
				tt.MockSetup(mockService)
			}

			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			assert.Equal(t, tt.ExpectedStatus, resp.StatusCode)

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			assert.JSONEq(t, tt.ExpectedBody, string(body))
		})
	}
}

func TestHandler_GetAllSubscriptions(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := servicemock.NewMockSubscriptionService(ctrl)
	subHandler := NewSubscriptionHandler(mockService)

	app := fiber.New()
	app.Get("/subscriptions", subHandler.GetAllSubscriptions)

	tests := []struct {
		Name           string
		RequestPage    int
		RequsetLimit   int
		ExpectedStatus int
		ExpectedBody   string
		MockSetup      func(ms *servicemock.MockSubscriptionService)
	}{
		{
			Name:           "Success_limit_and_page_less_default",
			RequestPage:    -1,
			RequsetLimit:   -1,
			ExpectedStatus: 200,
			ExpectedBody: `[
			{
			"id": 1,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},
			{
			"id": 2,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 3,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 4,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 5,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 6,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 7,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 8,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 9,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 10,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			}]`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				subs := make([]*models.Subscription, 10)

				for i := 0; i < 10; i++ {
					readyUUID, err := uuid.FromString("60601fee-2bf1-4721-ae6f-7636e79a0cba")
					if err != nil {
						t.Fatal(err)
					}

					endDate := "06-2025"

					service := &models.Service{
						ServiceName: "Yandex Plus",
						Price:       400,
					}

					subs[i] = &models.Subscription{
						ID:        i + 1,
						Service:   *service,
						UserID:    readyUUID,
						StartDate: "03-2025",
						EndDate:   &endDate,
					}
				}

				ms.EXPECT().GetAllSubscriptions(gomock.Any(), max(-1, DEFAULT_PAGE), max(-1, DEFAULT_LIMIT)).Return(subs, nil)
			},
		},
		{
			Name:           "Success_limit_and_page_more_default",
			RequestPage:    2,
			RequsetLimit:   11,
			ExpectedStatus: 200,
			ExpectedBody: `[
			{
			"id": 12,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 13,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 14,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 15,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 16,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 17,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 18,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 19,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 20,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 21,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			},{
			"id": 22,
			"service": {
				"service_name": "Yandex Plus",
				"price": 400
			},
			"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			"start_date": "03-2025",
			"end_date": "06-2025"
			}]`,
			MockSetup: func(ms *servicemock.MockSubscriptionService) {
				subs := make([]*models.Subscription, 11)

				for i := 12; i < 23; i++ {
					readyUUID, err := uuid.FromString("60601fee-2bf1-4721-ae6f-7636e79a0cba")
					if err != nil {
						t.Fatal(err)
					}

					endDate := "06-2025"

					service := &models.Service{
						ServiceName: "Yandex Plus",
						Price:       400,
					}

					subs[i-12] = &models.Subscription{
						ID:        i,
						Service:   *service,
						UserID:    readyUUID,
						StartDate: "03-2025",
						EndDate:   &endDate,
					}
				}

				ms.EXPECT().GetAllSubscriptions(gomock.Any(), max(2, DEFAULT_PAGE), max(11, DEFAULT_LIMIT)).Return(subs, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {

			url := fmt.Sprintf("/subscriptions?page=%v&limit=%v", tt.RequestPage, tt.RequsetLimit)

			req := httptest.NewRequest("GET", url, nil)
			req.Header.Set("Content-Type", "application/json")

			if tt.MockSetup != nil {
				tt.MockSetup(mockService)
			}

			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			assert.Equal(t, tt.ExpectedStatus, resp.StatusCode)

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			assert.JSONEq(t, tt.ExpectedBody, string(body))

		})
	}
}

func TestHandler_GetTotalPriceInPeriod(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := servicemock.NewMockSubscriptionService(ctrl)
	subHandler := NewSubscriptionHandler(mockService)

	app := fiber.New()
	app.Get("/subscriptions/total", subHandler.GetTotalPriceInPeriod)

	tests := []struct {
		Name               string
		Page               int
		Limit              int
		RequestStartDate   string
		RequestEndDate     string
		RequestUserID      string
		RequestServiceName string
		ExpectedStatus     int
		ExpectedBody       string
		MockSetup          func(ms *servicemock.MockSubscriptionService)
	}{
		{
			Name:               "Error_empty_dates",
			Page:               1,
			Limit:              10,
			RequestStartDate:   "",
			RequestEndDate:     "04-2025",
			RequestUserID:      "",
			RequestServiceName: "",
			ExpectedStatus:     400,
			ExpectedBody:       `{"msg": "date for period filter must be not empty"}`,
			MockSetup:          nil,
		},
		{
			Name:               "Error_invalid_dates_input",
			Page:               1,
			Limit:              10,
			RequestStartDate:   "13-2025",
			RequestEndDate:     "04-2025",
			RequestUserID:      "",
			RequestServiceName: "",
			ExpectedStatus:     400,
			ExpectedBody:       `{"msg": "invald input date"}`,
			MockSetup:          nil,
		},
		{
			Name:               "Error_endDate_before_startDate",
			Page:               1,
			Limit:              10,
			RequestStartDate:   "10-2025",
			RequestEndDate:     "08-2025",
			RequestUserID:      "",
			RequestServiceName: "",
			ExpectedStatus:     400,
			ExpectedBody:       `{"msg": "endDate before startDate"}`,
			MockSetup:          nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {

			url := fmt.Sprintf("/subscriptions/total/?page=%v&limit=%v&start_date=%s&end_date=%s&user_id=%s&service_name=%s", tt.Page, tt.Limit, tt.RequestStartDate, tt.RequestEndDate, tt.RequestUserID, tt.RequestServiceName)

			req := httptest.NewRequest("GET", url, nil)
			req.Header.Set("Content-Type", "application/json")

			if tt.MockSetup != nil {
				tt.MockSetup(mockService)
			}

			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			assert.Equal(t, tt.ExpectedStatus, resp.StatusCode)

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			assert.JSONEq(t, tt.ExpectedBody, string(body))
		})
	}
}
