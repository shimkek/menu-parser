package service

import (
	"context"
	"menu-parser/internal/domain"
	"menu-parser/internal/store/mongo"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ApiService struct {
	Store *mongo.Store
}

func NewApiService(store *mongo.Store) *ApiService {
	return &ApiService{
		Store: store,
	}
}

func (s *ApiService) CreateParsingTask(ctx context.Context, spreadsheetID, restaurantName string) (*domain.ParsingTask, error) {
	now := time.Now()

	task := domain.ParsingTask{
		ID:             primitive.NewObjectID(),
		SpreadsheetID:  spreadsheetID,
		RestaurantName: restaurantName,
		Status:         domain.StatusQueued,
		CreatedAt:      now,
		UpdatedAt:      now,
		RetryCount:     0,
	}

	err := s.Store.CreateParsingTask(ctx, task)
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (s *ApiService) GetParsingTask(ctx context.Context, taskID string) (*domain.ParsingTask, error) {
	return s.Store.GetParsingTaskByID(ctx, taskID)
}

func (s *ApiService) GetMenu(ctx context.Context, menuID string) (*domain.Menu, error) {
	return s.Store.GetMenuByID(ctx, menuID)
}
