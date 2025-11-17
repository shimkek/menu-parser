package http

import (
	"menu-parser/internal/domain"
	"menu-parser/internal/infra/broker"
	"menu-parser/internal/service"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var Validate *validator.Validate

type Handlers struct {
	apiService *service.ApiService
	publisher  *broker.Publisher
}

func NewHandlers(apiService *service.ApiService, publisher *broker.Publisher) *Handlers {
	Validate = validator.New(validator.WithRequiredStructEnabled())
	return &Handlers{
		apiService: apiService,
		publisher:  publisher,
	}
}

type ParseMenuPayload struct {
	SpreadsheetID  string `json:"spreadsheet_id" validate:"required"`
	RestaurantName string `json:"restaurant_name" validate:"required"`
}

// POST /parse
func (h *Handlers) CreateParsingTaskHandler(w http.ResponseWriter, r *http.Request) {
	var payload ParseMenuPayload
	if err := readJSON(w, r, &payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON payload: "+err.Error())
		return
	}
	if err := Validate.Struct(payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Validation error: "+err.Error())
		return
	}

	// create mongo entry
	task, err := h.apiService.CreateParsingTask(r.Context(), payload.SpreadsheetID, payload.RestaurantName)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to create parsing task")
		return
	}

	// send to queue
	err = h.publisher.PublishParsingTask(task.ID.Hex(), payload.SpreadsheetID, payload.RestaurantName)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to enqueue parsing task")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"task_id": task.ID.Hex(), "status": string(domain.StatusQueued)})
}

func (h *Handlers) GetParsingTaskHandler(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "task_id")
	if taskID == "" {
		writeJSONError(w, http.StatusBadRequest, "task_id is required")
		return
	}
	task, err := h.apiService.GetParsingTask(r.Context(), taskID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			writeJSONError(w, http.StatusNotFound, "Parsing task not found")
		} else {
			writeJSONError(w, http.StatusInternalServerError, "Failed to get parsing task")
		}
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *Handlers) GetMenuHandler(w http.ResponseWriter, r *http.Request) {
	menuID := chi.URLParam(r, "menu_id")
	if menuID == "" {
		writeJSONError(w, http.StatusBadRequest, "menu_id is required")
		return
	}
	menu, err := h.apiService.GetMenu(r.Context(), menuID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			writeJSONError(w, http.StatusNotFound, "Menu not found")
		} else {
			writeJSONError(w, http.StatusInternalServerError, "Failed to get menu")
		}
		return
	}
	writeJSON(w, http.StatusOK, menu)
}

func (h *Handlers) UpdateProductStatusHandler(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "product_id")
	if productID == "" {
		writeJSONError(w, http.StatusBadRequest, "product_id is required")
		return
	}

	type UpdateStatusPayload struct {
		MenuID    string `json:"menu_id" validate:"required"`
		NewStatus string `json:"status" validate:"required,oneof=available not_available deleted"`
		Reason    string `json:"reason" validate:"required"`
	}
	var payload UpdateStatusPayload
	if err := readJSON(w, r, &payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON payload: "+err.Error())
		return
	}
	if err := Validate.Struct(payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Validation error: "+err.Error())
		return
	}

	err := h.publisher.PublishProductStatus("product.status_changed", productID, payload.NewStatus, payload.Reason, "admin_123", payload.MenuID, time.Now())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to publish product status update")
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]any{"success": true, "message": "Status update queued"})
}

func (h *Handlers) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	dbStatus := "healthy"
	if err := h.apiService.Store.Client.Ping(r.Context(), nil); err != nil {
		dbStatus = "unhealthy"
	}
	queueStatus := "healthy"
	if h.publisher.Channel.IsClosed() {
		queueStatus = "unhealthy"
	}

	apiStatus := "healthy"
	if dbStatus != "healthy" || queueStatus != "healthy" {
		apiStatus = "unhealthy"
	}
	response := map[string]interface{}{
		"status":    apiStatus,
		"timestamp": time.Now(),
		"services": map[string]string{
			"database": dbStatus,
			"queue":    queueStatus,
		},
	}
	status := http.StatusOK
	if apiStatus != "healthy" {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, response)
}
