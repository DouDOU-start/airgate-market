package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/money"
	"github.com/DouDOU-start/airgate-market/internal/store"
)

type productRequest struct {
	Slug        string `json:"slug"`
	Name        string `json:"name" binding:"required,max=200"`
	CategoryID  *int64 `json:"category_id"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url" binding:"omitempty,max=2048"`
	Price       string `json:"price" binding:"required"`
	Enabled     *bool  `json:"enabled"`
	SortOrder   int    `json:"sort_order"`
}

type productEnabledRequest struct {
	Enabled *bool `json:"enabled" binding:"required"`
}

type inventoryRequest struct {
	Items []string `json:"items" binding:"required,min=1,max=1000"`
}

type adminInventoryItem struct {
	ID            int64      `json:"id"`
	Payload       string     `json:"payload"`
	Status        string     `json:"status"`
	OrderID       *int64     `json:"order_id,omitempty"`
	OrderNo       string     `json:"order_no,omitempty"`
	ReservedUntil *time.Time `json:"reserved_until,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	SoldAt        *time.Time `json:"sold_at,omitempty"`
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
	if !s.ensureSelectableCategory(c, m.CategoryID, 0) {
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
	if !s.ensureSelectableCategory(c, m.CategoryID, id) {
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

// ensureSelectableCategory 禁止把商品挂到已停用分类；编辑时允许保留原已停用分类不变。
func (s *Server) ensureSelectableCategory(c *gin.Context, categoryID *int64, productID int64) bool {
	if categoryID == nil {
		return true
	}
	category, err := s.store.GetCategory(c.Request.Context(), *categoryID)
	if err != nil {
		mapError(c, err)
		return false
	}
	if category.Enabled {
		return true
	}
	if productID > 0 {
		existing, err := s.store.GetProduct(c.Request.Context(), productID)
		if err != nil {
			mapError(c, err)
			return false
		}
		if existing.CategoryID != nil && *existing.CategoryID == *categoryID {
			return true
		}
	}
	writeError(c, http.StatusBadRequest, "category_disabled", "不能选择已停用的分类")
	return false
}

func (s *Server) setProductEnabled(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req productEnabledRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "商品上架状态不正确")
		return
	}
	item, err := s.store.SetProductEnabled(c.Request.Context(), id, *req.Enabled)
	if err != nil {
		mapError(c, err)
		return
	}
	item.Price = money.Format(item.PriceUnits)
	c.JSON(http.StatusOK, item)
}

func (s *Server) deleteProduct(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := s.store.DeleteProduct(c.Request.Context(), id); err != nil {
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

func (s *Server) listInventory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	status := strings.TrimSpace(c.Query("status"))
	if status == "all" {
		status = ""
	}
	if status != "" && status != "available" && status != "reserved" && status != "sold" {
		writeError(c, http.StatusBadRequest, "invalid_status", "库存状态不正确")
		return
	}
	limit, ok := parseInventoryQueryInt(c, "limit", 100, 1, 200)
	if !ok {
		return
	}
	offset, ok := parseInventoryQueryInt(c, "offset", 0, 0, 1000000)
	if !ok {
		return
	}
	encrypted, total, counts, err := s.store.ListInventory(c.Request.Context(), id, status, limit, offset)
	if err != nil {
		mapError(c, err)
		return
	}
	items := make([]adminInventoryItem, 0, len(encrypted))
	for _, item := range encrypted {
		plain, err := s.cipher.Decrypt(item.PayloadEnc)
		if err != nil {
			mapError(c, err)
			return
		}
		items = append(items, adminInventoryItem{
			ID:            item.ID,
			Payload:       plain,
			Status:        item.Status,
			OrderID:       item.OrderID,
			OrderNo:       item.OrderNo,
			ReservedUntil: item.ReservedUntil,
			CreatedAt:     item.CreatedAt,
			SoldAt:        item.SoldAt,
		})
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"counts": counts,
	})
}

func (s *Server) deleteInventory(c *gin.Context) {
	productID, itemID, ok := parseInventoryIDs(c)
	if !ok {
		return
	}
	if err := s.store.DeleteAvailableInventory(c.Request.Context(), productID, itemID); err != nil {
		writeInventoryMutationError(c, err, "只有可售库存可以删除")
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) writeOffInventory(c *gin.Context) {
	productID, itemID, ok := parseInventoryIDs(c)
	if !ok {
		return
	}
	if err := s.store.MarkInventorySold(c.Request.Context(), productID, itemID); err != nil {
		writeInventoryMutationError(c, err, "只有可售库存可以标记为已出货")
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) restoreInventory(c *gin.Context) {
	productID, itemID, ok := parseInventoryIDs(c)
	if !ok {
		return
	}
	if err := s.store.RestoreManualInventory(c.Request.Context(), productID, itemID); err != nil {
		writeInventoryMutationError(c, err, "只有手工出货且未关联订单的库存可以恢复")
		return
	}
	c.Status(http.StatusNoContent)
}

func parseInventoryIDs(c *gin.Context) (int64, int64, bool) {
	productID, ok := parseID(c)
	if !ok {
		return 0, 0, false
	}
	itemID, err := strconv.ParseInt(c.Param("item_id"), 10, 64)
	if err != nil || itemID < 1 {
		writeError(c, http.StatusBadRequest, "invalid_inventory_id", "库存 ID 不正确")
		return 0, 0, false
	}
	return productID, itemID, true
}

func writeInventoryMutationError(c *gin.Context, err error, invalidStateMessage string) {
	if errors.Is(err, store.ErrInvalidState) {
		writeError(c, http.StatusConflict, "invalid_inventory_state", invalidStateMessage)
		return
	}
	mapError(c, err)
}

func parseInventoryQueryInt(c *gin.Context, name string, fallback, minimum, maximum int) (int, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minimum || value > maximum {
		writeError(c, http.StatusBadRequest, "invalid_pagination", "库存分页参数不正确")
		return 0, false
	}
	return value, true
}

func (s *Server) listAdminOrders(c *gin.Context) {
	limit, ok := parseAdminOrderQueryInt(c, "limit", 50, 1, 200)
	if !ok {
		return
	}
	offset, ok := parseAdminOrderQueryInt(c, "offset", 0, 0, 1_000_000_000)
	if !ok {
		return
	}
	keyword := strings.TrimSpace(c.Query("q"))
	items, total, err := s.store.ListOrdersPage(c.Request.Context(), "", limit, offset, keyword)
	if err != nil {
		mapError(c, err)
		return
	}
	fillOrdersMoney(items)
	c.JSON(http.StatusOK, gin.H{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func parseAdminOrderQueryInt(c *gin.Context, name string, fallback, minimum, maximum int) (int, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minimum || value > maximum {
		writeError(c, http.StatusBadRequest, "invalid_order_pagination", "订单分页参数不正确")
		return 0, false
	}
	return value, true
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
	// 标识选填：优先手填，否则由名称生成；中文名无法转写时回落为时间戳标识。
	slug := store.NormalizeSlug(req.Slug)
	if slug == "" {
		slug = store.NormalizeSlug(req.Name)
	}
	if slug == "" {
		slug = fmt.Sprintf("product-%d", time.Now().UnixNano()%1_000_000_000_000)
	}
	imageURL, err := normalizeImageURL(req.ImageURL)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_image_url", "商品图片地址无效，请重新上传")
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
		CategoryID:  req.CategoryID,
		Description: strings.TrimSpace(req.Description),
		ImageURL:    imageURL,
		PriceUnits:  priceUnits,
		Enabled:     enabled,
		SortOrder:   req.SortOrder,
	}, true
}

func normalizeImageURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if validProductImageURL(raw) {
		return raw, nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return "", errors.New("非法商品图片地址")
	}
	return parsed.String(), nil
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(c, http.StatusBadRequest, "invalid_id", "资源 ID 不正确")
		return 0, false
	}
	return id, true
}
