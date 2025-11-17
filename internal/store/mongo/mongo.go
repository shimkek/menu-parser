package mongo

import (
	"context"
	"fmt"
	"log"
	"menu-parser/internal/domain"
	"os"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type Store struct {
	Client *mongo.Client
	Menus  *mongo.Collection
	Tasks  *mongo.Collection
	Audit  *mongo.Collection
}

func NewMongoStore() (*Store, error) {
	client, err := NewMongoConnection()
	if err != nil {
		return nil, err
	}

	var dbName string
	dbName = os.Getenv("MONGODB_NAME")
	if dbName == "" {
		dbName = "menu_parser"
	}

	database := client.Database(dbName)
	return &Store{
		Client: client,
		Menus:  database.Collection("menus"),
		Tasks:  database.Collection("parsing_tasks"),
		Audit:  database.Collection("product_status_audit"),
	}, nil
}

func NewMongoConnection() (*mongo.Client, error) {
	var uri string
	if uri = os.Getenv("MONGODB_URI"); uri == "" {
		return nil, fmt.Errorf("env variable MONGODB_URI is empty")
	}
	maxPool, _ := strconv.ParseUint(os.Getenv("MONGO_MAX_POOL"), 10, 64)
	minPool, _ := strconv.ParseUint(os.Getenv("MONGO_MIN_POOL"), 10, 64)

	// default values
	if maxPool == 0 {
		maxPool = 100
	}
	if minPool == 0 {
		minPool = 10
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	clientOptions := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(maxPool).
		SetMinPoolSize(minPool)

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		return nil, err
	}
	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		return nil, err
	}
	return client, nil
}
func (s *Store) UpdateTaskRetryInfo(ctx context.Context, taskID primitive.ObjectID, attempt int, time *time.Time) error {
	update := bson.M{
		"$set": bson.M{
			"retry_count": attempt,
		},
	}
	_, err := s.Tasks.UpdateByID(ctx, taskID, update)
	return err
}

func (s *Store) CreateParsingTask(ctx context.Context, parsingTask domain.ParsingTask) error {
	_, err := s.Tasks.InsertOne(ctx, parsingTask)
	return err
}

func (s *Store) UpdateParsingTaskStatusByID(ctx context.Context, taskID, status string) error {
	objectID, err := primitive.ObjectIDFromHex(taskID)
	if err != nil {
		return fmt.Errorf("invalid task ID: %w", err)
	}

	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": time.Now(),
		},
	}
	_, err = s.Tasks.UpdateByID(ctx, objectID, update)
	return err
}

func (s *Store) MarkParsingTaskCompleted(ctx context.Context, taskID, menuID string) error {
	taskIDPrimitive, err := primitive.ObjectIDFromHex(taskID)
	if err != nil {
		return fmt.Errorf("invalid task ID: %w", err)
	}
	menuIDPrimitive, err := primitive.ObjectIDFromHex(menuID)
	if err != nil {
		return fmt.Errorf("invalid menu ID: %w", err)
	}

	update := bson.M{
		"$set": bson.M{
			"status":     string(domain.StatusCompleted),
			"menu_id":    menuIDPrimitive,
			"updated_at": time.Now(),
		},
	}
	_, err = s.Tasks.UpdateByID(ctx, taskIDPrimitive, update)
	return err
}
func (s *Store) MarkParsingTaskFailed(ctx context.Context, taskID, error string) error {
	taskIDPrimitive, err := primitive.ObjectIDFromHex(taskID)
	if err != nil {
		return fmt.Errorf("invalid task ID: %w", err)
	}
	update := bson.M{
		"$set": bson.M{
			"status":        string(domain.StatusFailed),
			"error_message": error,
			"updated_at":    time.Now(),
		},
	}
	_, err = s.Tasks.UpdateByID(ctx, taskIDPrimitive, update)
	return err
}

func (s *Store) GetParsingTaskByID(ctx context.Context, taskID string) (*domain.ParsingTask, error) {
	objectID, err := primitive.ObjectIDFromHex(taskID)
	if err != nil {
		return nil, fmt.Errorf("invalid task ID: %w", err)
	}

	var task domain.ParsingTask
	err = s.Tasks.FindOne(ctx, bson.M{"_id": objectID}).Decode(&task)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *Store) GetMenuByID(ctx context.Context, menuID string) (*domain.Menu, error) {
	objectID, err := primitive.ObjectIDFromHex(menuID)
	if err != nil {
		return nil, fmt.Errorf("invalid menu ID: %w", err)
	}

	var menu domain.Menu
	err = s.Menus.FindOne(ctx, bson.M{"_id": objectID}).Decode(&menu)
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

func (s *Store) CreateMenu(ctx context.Context, menu domain.Menu) error {
	_, err := s.Menus.InsertOne(ctx, menu)
	return err
}

func (s *Store) UpdateProductStatus(ctx context.Context, menuID primitive.ObjectID, productID, status string) (string, error) {
	filter := bson.M{
		"_id":             menuID,
		"products.ext_id": productID,
	}
	log.Println(filter.String())
	// get menu for old status
	var menu domain.Menu
	err := s.Menus.FindOne(ctx, filter).Decode(&menu)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", fmt.Errorf("menu or product not found")
		}
		return "", err
	}

	// get product old status
	var oldStatus string
	for _, product := range menu.Products {
		if product.ExternalID == productID {
			oldStatus = product.Status
			break
		}
	}

	if oldStatus == "" {
		return "", fmt.Errorf("product with ID %s not found", productID)
	}

	// Now update the product status
	update := bson.M{
		"$set": bson.M{
			"products.$.status":     status,
			"products.$.updated_at": time.Now(),
		},
	}

	_, err = s.Menus.UpdateOne(ctx, filter, update)
	if err != nil {
		return "", err
	}

	return oldStatus, nil
}

func (s *Store) CreateProductStatusAudit(ctx context.Context, audit domain.ProductStatusAudit) error {
	_, err := s.Audit.InsertOne(ctx, audit)
	return err
}
