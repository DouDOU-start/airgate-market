package httpapi

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestNormalizeSiteSettings(t *testing.T) {
	validLogo := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("png"))
	item, err := normalizeSiteSettings(siteSettingsRequest{
		SiteName:        " AirGate 商城 ",
		SiteSubtitle:    " MARKET ",
		SiteLogo:        validLogo,
		CorePortalLabel: " AI 中转站 ",
		RechargeNotices: []string{" 请及时完成支付。 ", "", "请及时完成支付。", "支付成功后自动到账。"},
	})
	if err != nil {
		t.Fatalf("normalizeSiteSettings() error = %v", err)
	}
	if item.SiteName != "AirGate 商城" || item.SiteSubtitle != "MARKET" || item.CorePortalLabel != "AI 中转站" {
		t.Fatalf("配置未正确清理空白: %+v", item)
	}
	if _, err := normalizeSiteSettings(siteSettingsRequest{
		SiteName:        "商城",
		CorePortalLabel: strings.Repeat("长", 81),
	}); !errors.Is(err, errSiteSettingLength) {
		t.Fatalf("入口文案过长应拒绝, error = %v", err)
	}
	if len(item.RechargeNotices) != 2 || item.RechargeNotices[0] != "请及时完成支付。" || item.RechargeNotices[1] != "支付成功后自动到账。" {
		t.Fatalf("充值须知未正确清理: %+v", item.RechargeNotices)
	}
}

func TestNormalizeSiteSettingsRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		req  siteSettingsRequest
		want error
	}{
		{name: "站点名称为空", req: siteSettingsRequest{}, want: errEmptySiteName},
		{name: "图标格式错误", req: siteSettingsRequest{SiteName: "商城", SiteLogo: "data:image/svg+xml;base64,PHN2Zz4="}, want: errInvalidSiteLogo},
		{name: "图标过大", req: siteSettingsRequest{SiteName: "商城", SiteLogo: "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", maxSiteLogoBytes+1)))}, want: errSiteLogoTooLarge},
		{name: "充值须知过长", req: siteSettingsRequest{SiteName: "商城", RechargeNotices: []string{strings.Repeat("长", maxRechargeNoticeLength+1)}}, want: errSiteSettingLength},
		{name: "充值须知过多", req: siteSettingsRequest{SiteName: "商城", RechargeNotices: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"}}, want: errTooManyRechargeNotices},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := normalizeSiteSettings(tt.req)
			if !errors.Is(err, tt.want) {
				t.Fatalf("normalizeSiteSettings() error = %v, want %v", err, tt.want)
			}
		})
	}
}
