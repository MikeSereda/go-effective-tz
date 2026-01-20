package handlers

import (
	"errors"
	"mikesereda/go-gin/internal/http/getter"
	"mikesereda/go-gin/modules/apperrors"
	"mikesereda/go-gin/modules/subscriptions/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *subsHandler) PostSub(c *gin.Context) {
	var sub models.Subscription
	err := getter.GetRequest(c, &sub)
	if err == nil {
		err = h.subsUC.PostSub(sub)
		if err == nil {
			c.AbortWithStatusJSON(http.StatusOK, sub)
			return
		}
	}
	if errors.Is(err, apperrors.ErrInvalidRequest) {
		c.AbortWithStatusJSON(http.StatusBadRequest, nil)
		return
	}
	if errors.Is(err, apperrors.ErrConflict) {
		c.AbortWithStatusJSON(http.StatusBadRequest, nil)
		return
	}
	c.AbortWithStatusJSON(http.StatusInternalServerError, nil)
}
func (h *subsHandler) GetSubs(c *gin.Context) {
	userId := c.Query("userId")
	serviceName := c.Query("serviceName")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	subs, err := h.subsUC.GetSubs(userId, serviceName, startDate, endDate)
	if err == nil {
		c.AbortWithStatusJSON(http.StatusOK, subs)
		return
	}
	if errors.Is(err, apperrors.ErrInvalidRequest) {
		c.AbortWithStatusJSON(http.StatusBadRequest, nil)
		return
	}
	c.AbortWithStatusJSON(http.StatusInternalServerError, nil)
}
func (h *subsHandler) GetSubByPK(c *gin.Context) {
	userId := c.Query("userId")
	serviceName := c.Query("serviceName")
	if userId == "" || serviceName == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, nil)
		return
	}
	sub, err := h.subsUC.GetSubByPK(userId, serviceName)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, models.Subscription{})
		} else {
			c.AbortWithStatusJSON(http.StatusInternalServerError, models.Subscription{})
		}
		return
	}
	c.AbortWithStatusJSON(http.StatusOK, sub)
}
func (h *subsHandler) PatchSub(c *gin.Context) {
	var sub models.Subscription
	err := getter.GetRequest(c, &sub)
	if err == nil {
		err = h.subsUC.PatchSub(sub)
		if err == nil {
			c.AbortWithStatusJSON(http.StatusOK, sub)
			return
		}
		if errors.Is(err, apperrors.ErrNotFound){
			c.AbortWithStatusJSON(http.StatusNotFound, nil)
			return
		}
	}
	c.JSON(http.StatusBadRequest, nil)
}
func (h *subsHandler) DeleteSub(c *gin.Context) {
	userId := c.Query("userId")
	serviceName := c.Query("serviceName")
	if (userId != "" && serviceName != ""){
		err := h.subsUC.DeleteSubByPK(userId, serviceName)
		if err == nil {
			c.AbortWithStatusJSON(http.StatusOK, nil)
			return
		}
		c.AbortWithStatusJSON(http.StatusNotFound, nil)
		return
	}
	c.AbortWithStatusJSON(http.StatusBadRequest, nil)
}
func (h *subsHandler) GetSubsTotalCost(c *gin.Context) {
	userId := c.Query("userId")
	serviceName := c.Query("serviceName")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	cost, err := h.subsUC.GetSubsTotalCost(userId, serviceName, startDate, endDate)
	if err == nil {
		c.AbortWithStatusJSON(http.StatusOK, cost)
		return
	}
	if errors.Is(err, apperrors.ErrInvalidRequest) {
		c.AbortWithStatusJSON(http.StatusBadRequest, nil)
		return
	}
	c.AbortWithStatusJSON(http.StatusInternalServerError, nil)
}