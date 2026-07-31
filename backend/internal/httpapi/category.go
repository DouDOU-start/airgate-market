package httpapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/store"
)

type categoryRequest struct {
	Name      string `json:"name" binding:"required,max=80"`
	Enabled   *bool  `json:"enabled"`
	SortOrder int    `json:"sort_order"`
}

func (s *Server) listCategories(c *gin.Context) {
	items, err := s.store.ListCategories(c.Request.Context(), false)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) listAdminCategories(c *gin.Context) {
	items, err := s.store.ListCategories(c.Request.Context(), true)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) createCategory(c *gin.Context) {
	mutation, ok := bindCategory(c, true)
	if !ok {
		return
	}
	item, err := s.store.CreateCategory(c.Request.Context(), mutation)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (s *Server) updateCategory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	mutation, ok := bindCategory(c, false)
	if !ok {
		return
	}
	item, err := s.store.UpdateCategory(c.Request.Context(), id, mutation)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (s *Server) deleteCategory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := s.store.DeleteCategory(c.Request.Context(), id); err != nil {
		mapError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindCategory(c *gin.Context, creating bool) (store.CategoryMutation, bool) {
	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_category", "分类信息不完整")
		return store.CategoryMutation{}, false
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(c, http.StatusBadRequest, "invalid_category", "分类名称不能为空")
		return store.CategoryMutation{}, false
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	} else if !creating {
		enabled = false
	}
	return store.CategoryMutation{Name: name, Enabled: enabled, SortOrder: req.SortOrder}, true
}
