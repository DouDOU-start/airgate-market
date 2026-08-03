package httpapi

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/store"
)

const (
	maxSiteLogoBytes        = 512 << 10
	maxSiteSettingsBodySize = 800 << 10
	maxRechargeNoticeCount  = 10
	maxRechargeNoticeLength = 200
)

var (
	errEmptySiteName          = errors.New("站点名称不能为空")
	errInvalidSiteLogo        = errors.New("站点图标仅支持 PNG、JPG、WebP 或 ICO")
	errSiteLogoTooLarge       = errors.New("站点图标不能超过 512KB")
	errSiteSettingLength      = errors.New("站点配置文字过长")
	errTooManyRechargeNotices = errors.New("充值须知最多支持 10 条")
)

type siteSettingsRequest struct {
	SiteName        string   `json:"site_name"`
	SiteSubtitle    string   `json:"site_subtitle"`
	SiteLogo        string   `json:"site_logo"`
	CorePortalLabel string   `json:"core_portal_label"`
	RechargeNotices []string `json:"recharge_notices"`
}

func (s *Server) getSiteSettings(c *gin.Context) {
	item, err := s.store.GetSiteSettings(c.Request.Context())
	if err != nil {
		mapError(c, err)
		return
	}
	s.writeSiteSettings(c, item)
}

// writeSiteSettings 输出站点配置，并附带只读的 Core 门户地址（来自配置，非数据库字段）。
func (s *Server) writeSiteSettings(c *gin.Context, item store.SiteSettings) {
	c.Header("Cache-Control", "no-store")
	notices := item.RechargeNotices
	if notices == nil {
		notices = []string{}
	}
	c.JSON(http.StatusOK, gin.H{
		"site_name":         item.SiteName,
		"site_subtitle":     item.SiteSubtitle,
		"site_logo":         item.SiteLogo,
		"core_portal_label": item.CorePortalLabel,
		"recharge_notices":  notices,
		"updated_at":        item.UpdatedAt,
		"core_portal_url":   strings.TrimRight(s.cfg.CoreAuthorizeURL, "/"),
	})
}

func (s *Server) updateSiteSettings(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSiteSettingsBodySize)
	var req siteSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_site_settings", "站点配置信息不完整")
		return
	}
	item, err := normalizeSiteSettings(req)
	if err != nil {
		code := "invalid_site_settings"
		status := http.StatusBadRequest
		if errors.Is(err, errSiteLogoTooLarge) {
			code = "site_logo_too_large"
			status = http.StatusRequestEntityTooLarge
		} else if errors.Is(err, errInvalidSiteLogo) {
			code = "invalid_site_logo"
		}
		writeError(c, status, code, err.Error())
		return
	}
	updated, err := s.store.UpdateSiteSettings(c.Request.Context(), item)
	if err != nil {
		mapError(c, err)
		return
	}
	s.writeSiteSettings(c, updated)
}

func normalizeSiteSettings(req siteSettingsRequest) (store.SiteSettings, error) {
	item := store.SiteSettings{
		SiteName:        strings.TrimSpace(req.SiteName),
		SiteSubtitle:    strings.TrimSpace(req.SiteSubtitle),
		SiteLogo:        strings.TrimSpace(req.SiteLogo),
		CorePortalLabel: strings.TrimSpace(req.CorePortalLabel),
		RechargeNotices: make([]string, 0, len(req.RechargeNotices)),
	}
	if item.SiteName == "" {
		return store.SiteSettings{}, errEmptySiteName
	}
	if utf8.RuneCountInString(item.SiteName) > 80 ||
		utf8.RuneCountInString(item.SiteSubtitle) > 80 ||
		utf8.RuneCountInString(item.CorePortalLabel) > 80 {
		return store.SiteSettings{}, errSiteSettingLength
	}
	if err := validateSiteLogo(item.SiteLogo); err != nil {
		return store.SiteSettings{}, err
	}
	seen := make(map[string]struct{}, len(req.RechargeNotices))
	for _, raw := range req.RechargeNotices {
		notice := strings.TrimSpace(raw)
		if notice == "" {
			continue
		}
		if utf8.RuneCountInString(notice) > maxRechargeNoticeLength {
			return store.SiteSettings{}, errSiteSettingLength
		}
		if _, exists := seen[notice]; exists {
			continue
		}
		seen[notice] = struct{}{}
		item.RechargeNotices = append(item.RechargeNotices, notice)
	}
	if len(item.RechargeNotices) > maxRechargeNoticeCount {
		return store.SiteSettings{}, errTooManyRechargeNotices
	}
	return item, nil
}

func validateSiteLogo(raw string) error {
	if raw == "" {
		return nil
	}
	header, encoded, ok := strings.Cut(raw, ",")
	if !ok || encoded == "" {
		return errInvalidSiteLogo
	}
	allowed := header == "data:image/png;base64" || header == "data:image/jpeg;base64" || header == "data:image/webp;base64" || header == "data:image/x-icon;base64" || header == "data:image/vnd.microsoft.icon;base64"
	if !allowed {
		return errInvalidSiteLogo
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(decoded) == 0 {
		return errInvalidSiteLogo
	}
	if len(decoded) > maxSiteLogoBytes {
		return errSiteLogoTooLarge
	}
	return nil
}
