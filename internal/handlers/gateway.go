package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/repositories"
	"github.com/SPR/smart-payment-router/internal/services"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// GatewayHandler handles all gateway-related HTTP endpoints.
type GatewayHandler struct {
	healthService *services.GatewayHealthService
	gatewayRepo   repositories.GatewayRepository
}

// NewGatewayHandler constructs a GatewayHandler.
func NewGatewayHandler(
	healthService *services.GatewayHealthService,
	gatewayRepo repositories.GatewayRepository,
) *GatewayHandler {
	return &GatewayHandler{
		healthService: healthService,
		gatewayRepo:   gatewayRepo,
	}
}

// ListGateways godoc
// @Summary      List all gateways
// @Description  Returns all registered payment gateways with their configuration
// @Tags         gateways
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /gateways [get]
func (h *GatewayHandler) ListGateways(c *gin.Context) {
	gateways, err := h.gatewayRepo.ListAll(c.Request.Context())
	if err != nil {
		utils.Log.Error("ListGateways failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to fetch gateways"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gateways})
}

// GetGatewayHealth godoc
// @Summary      Gateway health overview
// @Description  Returns live health metrics for all gateways (Redis-cached)
// @Tags         gateways
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /gateways/health [get]
func (h *GatewayHandler) GetGatewayHealth(c *gin.Context) {
	gateways, err := h.healthService.ListAllHealth(c.Request.Context())
	if err != nil {
		utils.Log.Error("GetGatewayHealth failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to fetch gateway health"})
		return
	}

	// Build a richer response that separates UP / DEGRADED / DOWN.
	type healthEntry struct {
		ID             string               `json:"id"`
		Name           string               `json:"name"`
		Status         models.GatewayStatus `json:"status"`
		SuccessRate    float64              `json:"success_rate"`
		FailureRate    float64              `json:"failure_rate"`
		AvgLatencyMS   float64              `json:"avg_latency_ms"`
		RequestCount   int64                `json:"request_count"`
		LastFailureAt  interface{}          `json:"last_failure_at"`
	}

	entries := make([]healthEntry, 0, len(gateways))
	for _, gw := range gateways {
		entries = append(entries, healthEntry{
			ID:           gw.ID,
			Name:         gw.Name,
			Status:       gw.Status,
			SuccessRate:  gw.SuccessRate,
			FailureRate:  gw.FailureRate,
			AvgLatencyMS: gw.AverageLatency,
			RequestCount: gw.RequestCount,
			LastFailureAt: gw.LastFailureAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": entries})
}

// UpdateGatewayStatus godoc
// @Summary      Update gateway status
// @Description  Manually set a gateway's operational status (UP / DOWN / DEGRADED)
// @Tags         gateways
// @Accept       json
// @Produce      json
// @Param        id    path      string                     true  "Gateway ID"
// @Param        body  body      updateGatewayStatusRequest true  "Status payload"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /gateways/{id}/status [patch]
func (h *GatewayHandler) UpdateGatewayStatus(c *gin.Context) {
	id := c.Param("id")

	var req updateGatewayStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	if !isValidGatewayStatus(req.Status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "status must be one of: UP, DOWN, DEGRADED",
		})
		return
	}

	err := h.healthService.UpdateStatus(c.Request.Context(), id, models.GatewayStatus(req.Status))
	if err != nil {
		if err == repositories.ErrGatewayNotFound {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "gateway not found"})
			return
		}
		utils.Log.Error("UpdateGatewayStatus failed", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to update gateway status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "gateway status updated"})
}

type updateGatewayStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func isValidGatewayStatus(s string) bool {
	switch models.GatewayStatus(s) {
	case models.GatewayStatusUp, models.GatewayStatusDown, models.GatewayStatusDegraded:
		return true
	}
	return false
}
