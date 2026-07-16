package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/repositories"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// MerchantHandler handles merchant-related HTTP endpoints.
type MerchantHandler struct {
	merchantRepo repositories.MerchantRepository
}

// NewMerchantHandler constructs a MerchantHandler.
func NewMerchantHandler(merchantRepo repositories.MerchantRepository) *MerchantHandler {
	return &MerchantHandler{merchantRepo: merchantRepo}
}

// UpdateMerchant godoc
// @Summary      Update merchant configuration
// @Description  Update routing strategy, preferred gateway, retry count, or active status
// @Tags         merchants
// @Accept       json
// @Produce      json
// @Param        id    path      string                true  "Merchant ID"
// @Param        body  body      updateMerchantRequest true  "Update payload"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /merchant/{id} [patch]
func (h *MerchantHandler) UpdateMerchant(c *gin.Context) {
	id := c.Param("id")

	merchant, err := h.merchantRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == repositories.ErrMerchantNotFound {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "merchant not found"})
			return
		}
		utils.Log.Error("UpdateMerchant fetch failed", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to fetch merchant"})
		return
	}

	var req updateMerchantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	// Apply only the fields that were sent.
	if req.PreferredGateway != nil {
		merchant.PreferredGateway = *req.PreferredGateway
	}
	if req.RoutingStrategy != nil {
		if !isValidRoutingStrategy(*req.RoutingStrategy) {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "routing_strategy must be one of: preferred, success_rate, lowest_latency, round_robin",
			})
			return
		}
		merchant.RoutingStrategy = models.RoutingStrategy(*req.RoutingStrategy)
	}
	if req.RetryCount != nil {
		if *req.RetryCount < 0 || *req.RetryCount > 5 {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "retry_count must be between 0 and 5"})
			return
		}
		merchant.RetryCount = *req.RetryCount
	}
	if req.Active != nil {
		merchant.Active = *req.Active
	}

	if err := h.merchantRepo.Update(c.Request.Context(), merchant); err != nil {
		utils.Log.Error("UpdateMerchant save failed", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to update merchant"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": merchant})
}

type updateMerchantRequest struct {
	PreferredGateway *string `json:"preferred_gateway"`
	RoutingStrategy  *string `json:"routing_strategy"`
	RetryCount       *int    `json:"retry_count"`
	Active           *bool   `json:"active"`
}

func isValidRoutingStrategy(s string) bool {
	switch models.RoutingStrategy(s) {
	case models.StrategyPreferred, models.StrategySuccessRate, models.StrategyLowestLatency, models.StrategyRoundRobin:
		return true
	}
	return false
}
