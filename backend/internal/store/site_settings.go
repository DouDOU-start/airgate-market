package store

import (
	"context"

	"github.com/lib/pq"
)

// GetSiteSettings 查询商城品牌配置。
func (s *Store) GetSiteSettings(ctx context.Context) (SiteSettings, error) {
	var item SiteSettings
	err := s.db.QueryRowContext(ctx, `
		SELECT site_name, site_subtitle, site_logo, recharge_notices, updated_at
		FROM market_site_settings
		WHERE id = 1`,
	).Scan(&item.SiteName, &item.SiteSubtitle, &item.SiteLogo, pq.Array(&item.RechargeNotices), &item.UpdatedAt)
	return item, err
}

// UpdateSiteSettings 更新商城品牌配置。
func (s *Store) UpdateSiteSettings(ctx context.Context, item SiteSettings) (SiteSettings, error) {
	var updated SiteSettings
	err := s.db.QueryRowContext(ctx, `
		UPDATE market_site_settings
		SET site_name = $1,
		    site_subtitle = $2,
		    site_logo = $3,
		    recharge_notices = $4,
		    updated_at = NOW()
		WHERE id = 1
		RETURNING site_name, site_subtitle, site_logo, recharge_notices, updated_at`,
		item.SiteName, item.SiteSubtitle, item.SiteLogo, pq.Array(item.RechargeNotices),
	).Scan(&updated.SiteName, &updated.SiteSubtitle, &updated.SiteLogo, pq.Array(&updated.RechargeNotices), &updated.UpdatedAt)
	return updated, err
}
