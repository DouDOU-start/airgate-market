package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/money"
	"github.com/DouDOU-start/airgate-market/internal/store"
)

type productRequest struct {
	Slug        string `json:"slug"`
	Name        string `json:"name" binding:"required,max=200"`
	Description string `json:"description"`
	Price       string `json:"price" binding:"required"`
	Enabled     *bool  `json:"enabled"`
	SortOrder   int    `json:"sort_order"`
}

type inventoryRequest struct {
	Items []string `json:"items" binding:"required,min=1,max=1000"`
}

func (s *Server) listAdminProducts(c *gin.Context) {
	items, err := s.store.ListProducts(c.Request.Context(), true)
	if err != nil {
		mapError(c, err)
		return
	}
	for i := range items {
		items[i].Price = money.Format(items[i].PriceUnits)
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) createProduct(c *gin.Context) {
	m, ok := bindProduct(c, true)
	if !ok {
		return
	}
	item, err := s.store.CreateProduct(c.Request.Context(), m)
	if err != nil {
		mapError(c, err)
		return
	}
	item.Price = money.Format(item.PriceUnits)
	c.JSON(http.StatusCreated, item)
}

func (s *Server) updateProduct(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	m, ok := bindProduct(c, false)
	if !ok {
		return
	}
	item, err := s.store.UpdateProduct(c.Request.Context(), id, m)
	if err != nil {
		mapError(c, err)
		return
	}
	item.Price = money.Format(item.PriceUnits)
	c.JSON(http.StatusOK, item)
}

func (s *Server) disableProduct(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := s.store.DisableProduct(c.Request.Context(), id); err != nil {
		mapError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) addInventory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req inventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "库存内容不能为空，单次最多导入 1000 条")
		return
	}
	encrypted := make([]string, 0, len(req.Items))
	for _, raw := range req.Items {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		ciphertext, err := s.cipher.Encrypt(raw)
		if err != nil {
			mapError(c, err)
			return
		}
		encrypted = append(encrypted, ciphertext)
	}
	if len(encrypted) == 0 {
		writeError(c, http.StatusBadRequest, "empty_inventory", "没有可导入的库存")
		return
	}
	count, err := s.store.AddInventory(c.Request.Context(), id, encrypted)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"imported": count})
}

func (s *Server) listAdminOrders(c *gin.Context) {
	items, err := s.store.ListOrders(c.Request.Context(), "", 200)
	if err != nil {
		mapError(c, err)
		return
	}
	fillOrdersMoney(items)
	c.JSON(http.StatusOK, items)
}

func bindProduct(c *gin.Context, creating bool) (store.ProductMutation, bool) {
	var req productRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "商品信息不完整")
		return store.ProductMutation{}, false
	}
	priceUnits, err := money.Parse(req.Price)
	if err != nil || priceUnits <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_price", "价格必须大于 0，最多 8 位小数")
		return store.ProductMutation{}, false
	}
	slug := store.NormalizeSlug(req.Slug)
	if slug == "" {
		slug = store.NormalizeSlug(req.Name)
	}
	if slug == "" {
		writeError(c, http.StatusBadRequest, "invalid_slug", "请填写英文商品标识")
		return store.ProductMutation{}, false
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	} else if !creating {
		enabled = false
	}
	return store.ProductMutation{
		Slug:        slug,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		PriceUnits:  priceUnits,
		Enabled:     enabled,
		SortOrder:   req.SortOrder,
	}, true
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(c, http.StatusBadRequest, "invalid_id", "资源 ID 不正确")
		return 0, false
	}
	return id, true
}
