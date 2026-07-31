package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNormalizeImageURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "空地址", raw: "", want: ""},
		{name: "HTTPS 图片", raw: " https://cdn.example.com/product/a.png ", want: "https://cdn.example.com/product/a.png"},
		{name: "HTTP 图片", raw: "http://cdn.example.com/a.jpg", want: "http://cdn.example.com/a.jpg"},
		{name: "上传图片", raw: "/api/v1/product-images/0123456789abcdef0123456789abcdef.png", want: "/api/v1/product-images/0123456789abcdef0123456789abcdef.png"},
		{name: "拒绝脚本协议", raw: "javascript:alert(1)", wantErr: true},
		{name: "拒绝其他相对路径", raw: "/uploads/a.png", wantErr: true},
		{name: "拒绝内嵌凭证", raw: "https://user:pass@example.com/a.png", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeImageURL(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalizeImageURL() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("normalizeImageURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseInventoryQueryInt(t *testing.T) {
	tests := []struct {
		name  string
		raw   string
		want  int
		valid bool
	}{
		{name: "默认值", want: 100, valid: true},
		{name: "有效值", raw: "50", want: 50, valid: true},
		{name: "低于范围", raw: "0"},
		{name: "超过范围", raw: "201"},
		{name: "非数字", raw: "invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, _ := gin.CreateTestContext(httptest.NewRecorder())
			context.Request = httptest.NewRequest(http.MethodGet, "/?limit="+tt.raw, nil)
			got, valid := parseInventoryQueryInt(context, "limit", 100, 1, 200)
			if got != tt.want || valid != tt.valid {
				t.Fatalf("parseInventoryQueryInt() = (%d, %v), want (%d, %v)", got, valid, tt.want, tt.valid)
			}
		})
	}
}

func TestParseAdminOrderQueryInt(t *testing.T) {
	tests := []struct {
		name  string
		raw   string
		want  int
		valid bool
	}{
		{name: "默认值", want: 50, valid: true},
		{name: "有效值", raw: "100", want: 100, valid: true},
		{name: "允许零偏移", raw: "0", want: 0, valid: true},
		{name: "低于范围", raw: "-1"},
		{name: "超过范围", raw: "201"},
		{name: "非数字", raw: "invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, _ := gin.CreateTestContext(httptest.NewRecorder())
			context.Request = httptest.NewRequest(http.MethodGet, "/?limit="+tt.raw, nil)
			got, valid := parseAdminOrderQueryInt(context, "limit", 50, 0, 200)
			if got != tt.want || valid != tt.valid {
				t.Fatalf("parseAdminOrderQueryInt() = (%d, %v), want (%d, %v)", got, valid, tt.want, tt.valid)
			}
		})
	}
}
