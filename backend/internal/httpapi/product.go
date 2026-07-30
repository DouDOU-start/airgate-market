package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/money"
)

func (s *Server) listProducts(c *gin.Context) {
	items, err := s.store.ListProducts(c.Request.Context(), false)
	if err != nil {
		mapError(c, err)
		return
	}
	for i := range items {
		items[i].Price = money.Format(items[i].PriceUnits)
	}
	c.JSON(http.StatusOK, items)
}
