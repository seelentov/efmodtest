package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"efmobtest/internal/model"
	"efmobtest/internal/service"
)

type Handler struct {
	service *service.SubscriptionService
	logger  *logrus.Logger
}

func New(service *service.SubscriptionService, logger *logrus.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// @title efmobtest API
// @version 1.0
// @description REST API для агрегации данных об онлайн-подписках
// @host localhost:8080
// @BasePath /api/v1
func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	{
		api.POST("/subscriptions", h.createSubscription)
		api.GET("/subscriptions", h.getAllSubscriptions)
		api.GET("/subscriptions/:id", h.getSubscriptionByID)
		api.PUT("/subscriptions/:id", h.updateSubscription)
		api.DELETE("/subscriptions/:id", h.deleteSubscription)
		api.POST("/subscriptions/total-cost", h.getTotalCost)
	}
	return router
}

// createSubscription godoc
// @Summary Создать подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body model.Subscription true "Данные подписки"
// @Success 201 {object} map[string]int
// @Failure 400 {object} map[string]string
// @Router /subscriptions [post]
func (h *Handler) createSubscription(c *gin.Context) {
	var sub model.Subscription
	if err := c.ShouldBindJSON(&sub); err != nil {
		h.logger.Warnf("Invalid create request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.service.Create(c.Request.Context(), sub)
	if err != nil {
		h.logger.Errorf("Failed to create subscription: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// getAllSubscriptions godoc
// @Summary Получить все подписки
// @Tags subscriptions
// @Produce json
// @Success 200 {array} model.Subscription
// @Router /subscriptions [get]
func (h *Handler) getAllSubscriptions(c *gin.Context) {
	subs, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		h.logger.Errorf("Failed to get all subscriptions: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, subs)
}

// getSubscriptionByID godoc
// @Summary Получить подписку по ID
// @Tags subscriptions
// @Produce json
// @Param id path int true "ID подписки"
// @Success 200 {object} model.Subscription
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id} [get]
func (h *Handler) getSubscriptionByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	sub, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		h.logger.Warnf("Subscription not found: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, sub)
}

// updateSubscription godoc
// @Summary Обновить подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки"
// @Param subscription body model.Subscription true "Новые данные подписки"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /subscriptions/{id} [put]
func (h *Handler) updateSubscription(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var sub model.Subscription
	if err := c.ShouldBindJSON(&sub); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Update(c.Request.Context(), id, sub); err != nil {
		h.logger.Errorf("Failed to update subscription %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

// deleteSubscription godoc
// @Summary Удалить подписку
// @Tags subscriptions
// @Param id path int true "ID подписки"
// @Success 200 {object} map[string]string
// @Router /subscriptions/{id} [delete]
func (h *Handler) deleteSubscription(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		h.logger.Errorf("Failed to delete subscription %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// getTotalCost godoc
// @Summary Получить суммарную стоимость подписок за период
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body service.TotalCostRequest true "Фильтр и период"
// @Success 200 {object} map[string]int
// @Failure 400 {object} map[string]string
// @Router /subscriptions/total-cost [post]
func (h *Handler) getTotalCost(c *gin.Context) {
	var req service.TotalCostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	total, err := h.service.GetTotalCost(c.Request.Context(), req)
	if err != nil {
		h.logger.Errorf("Failed to calculate total cost: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"total_cost_rub": total})
}
