package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hallelujah-shih/ssh-multihop/internal/db"
	"github.com/hallelujah-shih/ssh-multihop/internal/service"
	"github.com/hallelujah-shih/ssh-multihop/internal/util"
	"go.uber.org/zap"
)

// Handlers handles HTTP requests
type Handlers struct {
	service *service.ForwardService
}

// New creates a new Handlers instance
func New(svc *service.ForwardService) *Handlers {
	return &Handlers{
		service: svc,
	}
}

// ErrorResponse represents a standard error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

// CreateForwardRequest represents the request to create a forward
type CreateForwardRequest struct {
	Type        db.ForwardType `json:"type" binding:"required,oneof=local_listen_to_remote remote_listen_to_local remote_listen_to_remote"`
	ListenHost  string         `json:"listen_host" binding:"required"`
	ServiceHost string         `json:"service_host" binding:"required"`
	ListenAddr  string         `json:"listen_addr" binding:"required"`
	ServiceAddr string         `json:"service_addr" binding:"required"`
	MaxConns    int            `json:"max_conns" binding:"omitempty,min=0"`
	Description string         `json:"description" binding:"omitempty,max=500"`
}

// CreateForward handles POST /api/v1/forwards
func (h *Handlers) CreateForward(c *gin.Context) {
	var req CreateForwardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zap.L().Warn("Invalid create forward request", zap.Error(err))
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request",
			Details: err.Error(),
		})
		return
	}

	// Parse and validate addresses
	_, _, err := util.ParseAddress(req.ListenAddr)
	if err != nil {
		zap.L().Warn("Invalid listen_addr", zap.String("listen_addr", req.ListenAddr), zap.Error(err))
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid listen_addr",
			Details: err.Error(),
			Code:    "INVALID_LISTEN_ADDR",
		})
		return
	}

	_, _, err = util.ParseAddress(req.ServiceAddr)
	if err != nil {
		zap.L().Warn("Invalid service_addr", zap.String("service_addr", req.ServiceAddr), zap.Error(err))
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid service_addr",
			Details: err.Error(),
			Code:    "INVALID_SERVICE_ADDR",
		})
		return
	}

	// Type-specific validation
	if err := validateForwardType(&req); err != nil {
		zap.L().Warn("Invalid forward type configuration", zap.Error(err))
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   err.Error(),
			Details: err.Error(),
			Code:    "INVALID_CONFIGURATION",
		})
		return
	}

	// Create forward
	forward := &db.Forward{
		Type:        req.Type,
		ListenHost:  req.ListenHost,
		ServiceHost: req.ServiceHost,
		ListenAddr:  req.ListenAddr,
		ServiceAddr: req.ServiceAddr,
		MaxConns:    req.MaxConns,
		Description: req.Description,
	}

	if err := h.service.CreateForward(forward); err != nil {
		zap.L().Error("Failed to create forward",
			zap.String("type", string(req.Type)),
			zap.String("listen_host", req.ListenHost),
			zap.String("listen_addr", req.ListenAddr),
			zap.String("service_host", req.ServiceHost),
			zap.String("service_addr", req.ServiceAddr),
			zap.Error(err))
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to create forward",
			Details: err.Error(),
			Code:    "CREATE_FAILED",
		})
		return
	}

	zap.L().Info("Forward created",
		zap.String("id", forward.ID),
		zap.String("type", string(forward.Type)))
	c.JSON(http.StatusCreated, forward)
}

// validateForwardType validates the forward type configuration
func validateForwardType(req *CreateForwardRequest) error {
	switch req.Type {
	case db.LocalListenToRemote:
		if req.ListenHost != "local" {
			return fmt.Errorf("local_listen_to_remote must have listen_host='local'")
		}
		if req.ServiceHost == "local" {
			return fmt.Errorf("local_listen_to_remote cannot have service_host='local'")
		}

	case db.RemoteListenToLocal:
		if req.ListenHost == "local" {
			return fmt.Errorf("remote_listen_to_local cannot have listen_host='local'")
		}
		if req.ServiceHost != "local" {
			return fmt.Errorf("remote_listen_to_local must have service_host='local'")
		}

	case db.RemoteListenToRemote:
		if req.ListenHost == "local" {
			return fmt.Errorf("remote_listen_to_remote cannot have listen_host='local'")
		}
		if req.ServiceHost == "local" {
			return fmt.Errorf("remote_listen_to_remote cannot have service_host='local'")
		}

	default:
		return fmt.Errorf("unknown forward type: %s", req.Type)
	}

	return nil
}

// ListForwards handles GET /api/v1/forwards
func (h *Handlers) ListForwards(c *gin.Context) {
	forwards, err := h.service.ListForwards()
	if err != nil {
		zap.L().Error("Failed to list forwards", zap.Error(err))
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to list forwards",
			Details: err.Error(),
			Code:    "LIST_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, forwards)
}

// GetForward handles GET /api/v1/forwards/:id
func (h *Handlers) GetForward(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid forward ID",
			Code:  "INVALID_ID",
		})
		return
	}

	forward, err := h.service.GetForward(id)
	if err != nil {
		if errors.Is(err, service.ErrForwardNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Forward not found",
				Details: fmt.Sprintf("forward with id '%s' does not exist", id),
				Code:    "NOT_FOUND",
			})
			return
		}

		zap.L().Error("Failed to get forward", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get forward",
			Details: err.Error(),
			Code:    "GET_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, forward)
}

// DeleteForward handles DELETE /api/v1/forwards/:id
func (h *Handlers) DeleteForward(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid forward ID",
			Code:  "INVALID_ID",
		})
		return
	}

	if err := h.service.DeleteForward(id); err != nil {
		if errors.Is(err, service.ErrForwardNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Forward not found",
				Details: fmt.Sprintf("forward with id '%s' does not exist", id),
				Code:    "NOT_FOUND",
			})
			return
		}

		zap.L().Error("Failed to delete forward", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to delete forward",
			Details: err.Error(),
			Code:    "DELETE_FAILED",
		})
		return
	}

	zap.L().Info("Forward deleted", zap.String("id", id))
	c.JSON(http.StatusOK, gin.H{
		"message": "forward deleted",
		"id":      id,
	})
}

// ListStatuses handles GET /api/v1/status
func (h *Handlers) ListStatuses(c *gin.Context) {
	statuses, err := h.service.ListStatuses()
	if err != nil {
		zap.L().Error("Failed to list statuses", zap.Error(err))
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to list statuses",
			Details: err.Error(),
			Code:    "LIST_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, statuses)
}

// GetStatus handles GET /api/v1/status/:id
func (h *Handlers) GetStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid forward ID",
			Code:  "INVALID_ID",
		})
		return
	}

	status, err := h.service.GetStatus(id)
	if err != nil {
		if errors.Is(err, service.ErrStatusNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Status not found",
				Details: fmt.Sprintf("status for forward '%s' does not exist", id),
				Code:    "NOT_FOUND",
			})
			return
		}

		zap.L().Error("Failed to get status", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get status",
			Details: err.Error(),
			Code:    "GET_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, status)
}

// HealthCheck handles GET /health
func (h *Handlers) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}
