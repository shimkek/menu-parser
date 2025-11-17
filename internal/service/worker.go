package service

import (
	"context"
	"fmt"
	"log"
	"menu-parser/internal/domain"
	"menu-parser/internal/store/mongo"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"google.golang.org/api/sheets/v4"
)

type WorkerService struct {
	store         *mongo.Store
	sheetsService *sheets.Service
}

func NewWorkerService(store *mongo.Store, sheetsService *sheets.Service) *WorkerService {
	return &WorkerService{
		store:         store,
		sheetsService: sheetsService,
	}
}

func (s *WorkerService) UpdateTaskStatus(ctx context.Context, taskID string, status string) error {
	log.Printf("Updating task %s status to %s", taskID, status)
	return s.store.UpdateParsingTaskStatusByID(ctx, taskID, status)
}

func (s *WorkerService) MarkParsingTaskCompleted(ctx context.Context, taskID, menuID string) error {
	log.Printf("Updating task %s status to %s", taskID, string(domain.StatusCompleted))
	return s.store.MarkParsingTaskCompleted(ctx, taskID, menuID)
}
func (s *WorkerService) MarkParsingTaskFailed(ctx context.Context, taskID, error string) error {
	log.Printf("Updating task %s status to %s", taskID, string(domain.StatusCompleted))
	return s.store.MarkParsingTaskFailed(ctx, taskID, error)
}

func (s *WorkerService) ParseAndStoreMenu(ctx context.Context, spreadsheetID, restaurantName string) (string, error) {
	menu, err := s.parseSpreadsheet(spreadsheetID, restaurantName)
	if err != nil {
		return "", err
	}

	err = s.store.CreateMenu(ctx, *menu)
	if err != nil {
		return "", err
	}

	return menu.ID.Hex(), nil
}
func (s *WorkerService) parseSpreadsheet(spreadsheetID, restaurantName string) (*domain.Menu, error) {
	readRange := "A3:Z"

	resp, err := s.sheetsService.Spreadsheets.Values.Get(spreadsheetID, readRange).Do()
	if err != nil {
		return nil, err
	}

	rows := resp.Values

	// Helpers to avoid panics
	get := func(row []interface{}, idx int) string {
		if idx >= len(row) || row[idx] == nil {
			return ""
		}
		return fmt.Sprintf("%v", row[idx])
	}

	getInt := func(row []interface{}, idx int) int {
		v := get(row, idx)
		if v == "" {
			return 0
		}
		i, _ := strconv.Atoi(v)
		return i
	}

	getFloat := func(row []interface{}, idx int) float64 {
		v := get(row, idx)
		if v == "" {
			return 0
		}
		f, _ := strconv.ParseFloat(v, 64)
		return f
	}

	getBool := func(row []interface{}, idx int) bool {
		return strings.ToUpper(get(row, idx)) == "TRUE"
	}

	// STATE
	var products []domain.Product
	var attributeGroups []domain.AttributeGroup
	var attributes []domain.Attribute
	var currentProduct *domain.Product
	var currentGroup *domain.AttributeGroup

	for _, row := range rows {

		productID := get(row, 0)
		groupID := get(row, 5)
		attributeID := get(row, 9)

		// -------------------------------
		// CASE 1 — NEW PRODUCT
		// -------------------------------
		if productID != "" {
			// Close previous state
			if currentGroup != nil {
				currentProduct.AttributeGroups = append(currentProduct.AttributeGroups, *currentGroup)
				currentGroup = nil
			}
			if currentProduct != nil {
				products = append(products, *currentProduct)
			}

			currentProduct = &domain.Product{
				ExternalID:      productID,
				Status:          "available",
				Name:            get(row, 1),
				IsCombo:         getBool(row, 2),
				Price:           int(getFloat(row, 3)),
				Description:     get(row, 4),
				AttributeGroups: []domain.AttributeGroup{},
			}

			continue
		}

		// -------------------------------
		// CASE 2 — NEW ATTRIBUTE GROUP
		// -------------------------------
		if groupID != "" {
			// finish previous group
			if currentGroup != nil {
				currentProduct.AttributeGroups = append(currentProduct.AttributeGroups, *currentGroup)
				attributeGroups = append(attributeGroups, *currentGroup)
			}

			currentGroup = &domain.AttributeGroup{
				ExternalID: groupID,
				Name:       get(row, 6),
				Min:        getInt(row, 7),
				Max:        getInt(row, 8),
				Attributes: []domain.Attribute{},
			}

		}

		// -------------------------------
		// CASE 3 — ATTRIBUTE ROW
		// -------------------------------
		if attributeID != "" {
			attr := domain.Attribute{
				ExternalID: attributeID,
				Name:       get(row, 10),
				Min:        getInt(row, 11),
				Max:        getInt(row, 12),
				Price:      int(getFloat(row, 13)),
			}

			if currentGroup != nil {
				currentGroup.Attributes = append(currentGroup.Attributes, attr)
				attributes = append(attributes, attr)
			}

			continue
		}

		// Empty rows → ignore
	}

	// Close last product
	if currentGroup != nil {
		currentProduct.AttributeGroups = append(currentProduct.AttributeGroups, *currentGroup)
		attributeGroups = append(attributeGroups, *currentGroup)
	}
	if currentProduct != nil {
		products = append(products, *currentProduct)
	}

	now := time.Now()

	menu := &domain.Menu{
		ID:              primitive.NewObjectID(),
		Name:            restaurantName,
		RestaurantID:    "123",
		Products:        products,
		AttributeGroups: attributeGroups,
		Attributes:      attributes,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	return menu, nil
}

func (s *WorkerService) ProcessParsingTaskMessage(parsingTask domain.ParsingTask) error {
	log.Printf("Processing parsing task %s for spreadsheet ID: %s", parsingTask.ID.Hex(), parsingTask.SpreadsheetID)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	err := s.UpdateTaskStatus(ctx, parsingTask.ID.Hex(), string(domain.StatusProcessing))
	if err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	maxRetries := 3
	baseDelay := 5 * time.Second

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// Update retry count in database if this is a retry
		if attempt > 0 {
			now := time.Now()

			err := s.store.UpdateTaskRetryInfo(ctx, parsingTask.ID, attempt, &now)
			if err != nil {
				log.Printf("Failed to update retry info for attempt %d: %v", attempt, err)
			}

			delay := time.Duration(1<<uint(attempt-1)) * baseDelay // 5s, 10s, 20s
			log.Printf("Retrying parsing task %s (attempt %d/%d) after %v delay", parsingTask.ID.Hex(), attempt+1, maxRetries+1, delay)
			time.Sleep(delay)
		}

		menuID, err := s.ParseAndStoreMenu(ctx, parsingTask.SpreadsheetID, parsingTask.RestaurantName)
		if err == nil {
			err = s.MarkParsingTaskCompleted(ctx, parsingTask.ID.Hex(), menuID)
			if err != nil {
				log.Printf("Failed to mark task as completed: %v", err)
				return fmt.Errorf("failed to update task status to completed: %w", err)
			}

			log.Printf("Successfully completed parsing task %s after %d attempts", parsingTask.ID.Hex(), attempt+1)
			return nil
		}

		log.Printf("Parsing attempt %d failed for task %s: %v", attempt+1, parsingTask.ID.Hex(), err)

		// If this was the last attempt, mark as failed
		if attempt == maxRetries {
			finalErr := s.MarkParsingTaskFailed(ctx, parsingTask.ID.Hex(), err.Error())
			if finalErr != nil {
				log.Printf("Failed to mark task as failed: %v", finalErr)
			}
			return fmt.Errorf("failed to parse and store menu after %d attempts: %w", maxRetries+1, err)
		}
	}

	// This should never be reached, but just in case
	return fmt.Errorf("unexpected end of retry loop")
}

func (s *WorkerService) ProcessStatusAuditMessage(statusAudit domain.ProductStatusAudit) error {
	// update product status in the menu
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()

	oldStatus, err := s.store.UpdateProductStatus(ctx, statusAudit.MenuID, statusAudit.ProductID, statusAudit.NewStatus)
	if err != nil {
		return fmt.Errorf("failed to update product status: %w", err)
	}
	statusAudit.OldStatus = oldStatus
	err = s.store.CreateProductStatusAudit(ctx, statusAudit)
	if err != nil {
		return fmt.Errorf("failed to create product status audit: %w", err)
	}
	return nil
}
