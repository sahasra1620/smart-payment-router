package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/repositories"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/services"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// RoutingHandler handles payment routing endpoints.
type RoutingHandler struct {
	routingService *services.RoutingService
	historyRepo    repositories.RoutingHistoryRepository
}

// NewRoutingHandler constructs a RoutingHandler.
func NewRoutingHandler(
	routingService *services.RoutingService,
	historyRepo repositories.RoutingHistoryRepository,
) *RoutingHandler {
	return &RoutingHandler{
		routingService: routingService,
		historyRepo:    historyRepo,
	}
}

// RoutePayment godoc
// @Summary      Route a payment
// @Description  Accepts a payment request and returns the optimal gateway routing decision
// @Tags         routing
// @Accept       json
// @Produce      json
// @Param        body  body      routePaymentRequest    true  "Payment request"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      422   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /route [post]
func (h *RoutingHandler) RoutePayment(c *gin.Context) {
	var req routePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	if !isValidPaymentMethod(req.PaymentMethod) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "payment_method must be one of: UPI, CARD, NET_BANKING",
		})
		return
	}

	if req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "amount must be greater than 0"})
		return
	}

	engineReq := router.RoutingRequest{
		PaymentID:     req.PaymentID,
		MerchantID:    req.MerchantID,
		Amount:        req.Amount,
		PaymentMethod: models.PaymentMethod(req.PaymentMethod),
	}

	history, err := h.routingService.RoutePayment(c.Request.Context(), engineReq)
	if err != nil {
		if errors.Is(err, router.ErrNoGatewayAvailable) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"success": false,
				"error":   "no gateway available for this payment",
			})
			return
		}
		utils.Log.Error("RoutePayment failed",
			zap.String("payment_id", req.PaymentID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "routing failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": history})
}

// GetRouteByID godoc
// @Summary      Get routing decision by payment ID
// @Description  Returns the routing history record for a specific payment
// @Tags         routing
// @Produce      json
// @Param        id   path      string  true  "Payment ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /route/{id} [get]
func (h *RoutingHandler) GetRouteByID(c *gin.Context) {
	paymentID := c.Param("id")

	entry, err := h.historyRepo.GetByPaymentID(c.Request.Context(), paymentID)
	if err != nil {
		utils.Log.Error("GetRouteByID failed", zap.String("payment_id", paymentID), zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "routing record not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": entry})
}

// GetHistory godoc
// @Summary      List routing history
// @Description  Returns paginated routing history across all payments
// @Tags         routing
// @Produce      json
// @Param        limit   query     int  false  "Page size (default 20)"
// @Param        offset  query     int  false  "Offset (default 0)"
// @Success      200     {object}  map[string]interface{}
// @Failure      500     {object}  map[string]interface{}
// @Router       /history [get]
func (h *RoutingHandler) GetHistory(c *gin.Context) {
	limit := parseQueryInt(c, "limit", 20)
	offset := parseQueryInt(c, "offset", 0)

	entries, total, err := h.historyRepo.List(c.Request.Context(), limit, offset)
	if err != nil {
		utils.Log.Error("GetHistory failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to fetch history"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"entries": entries,
			"total":   total,
			"limit":   limit,
			"offset":  offset,
		},
	})
}

// ── Request types ─────────────────────────────────────────────────────────────

type routePaymentRequest struct {
	PaymentID     string  `json:"payment_id"     binding:"required"`
	MerchantID    string  `json:"merchant_id"    binding:"required"`
	Amount        float64 `json:"amount"         binding:"required"`
	PaymentMethod string  `json:"payment_method" binding:"required"`
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func isValidPaymentMethod(m string) bool {
	switch models.PaymentMethod(m) {
	case models.PaymentMethodUPI, models.PaymentMethodCard, models.PaymentMethodNetBanking:
		return true
	}
	return false
}

func parseQueryInt(c *gin.Context, key string, defaultVal int) int {
	raw := c.Query(key)
	if raw == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val < 0 {
		return defaultVal
	}
	return val
}
