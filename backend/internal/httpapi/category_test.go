package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/store"
)

func TestBindCategory(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		creating    bool
		wantOK      bool
		wantName    string
		wantEnabled bool
		wantSort    int
		wantStatus  int
	}{
		{
			name:        "创建时去除分类名称两侧空格",
			body:        `{"name":"  软件授权  ","sort_order":12}`,
			creating:    true,
			wantOK:      true,
			wantName:    "软件授权",
			wantEnabled: true,
			wantSort:    12,
			wantStatus:  http.StatusOK,
		},
		{
			name:        "允许显式停用分类",
			body:        `{"name":"礼品卡","enabled":false,"sort_order":3}`,
			creating:    false,
			wantOK:      true,
			wantName:    "礼品卡",
			wantEnabled: false,
			wantSort:    3,
			wantStatus:  http.StatusOK,
		},
		{
			name:       "拒绝只有空格的分类名称",
			body:       `{"name":"   "}`,
			creating:   true,
			wantOK:     false,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "拒绝缺少名称的分类",
			body:       `{"enabled":true}`,
			creating:   true,
			wantOK:     false,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			context.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/categories", strings.NewReader(tt.body))
			context.Request.Header.Set("Content-Type", "application/json")

			mutation, ok := bindCategory(context, tt.creating)
			if ok != tt.wantOK {
				t.Fatalf("bindCategory() 是否成功 = %v，期望 %v", ok, tt.wantOK)
			}
			if recorder.Code != tt.wantStatus {
				t.Fatalf("HTTP 状态码 = %d，期望 %d", recorder.Code, tt.wantStatus)
			}
			if !tt.wantOK {
				if !strings.Contains(recorder.Body.String(), `"error":"invalid_category"`) {
					t.Fatalf("错误响应未包含 invalid_category：%s", recorder.Body.String())
				}
				return
			}
			if mutation.Name != tt.wantName || mutation.Enabled != tt.wantEnabled || mutation.SortOrder != tt.wantSort {
				t.Fatalf("bindCategory() = %#v", mutation)
			}
		})
	}
}

func TestMapCategoryErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "分类重名", err: store.ErrAlreadyExists, wantStatus: http.StatusConflict, wantCode: "already_exists"},
		{name: "分类不存在", err: store.ErrInvalidCategory, wantStatus: http.StatusBadRequest, wantCode: "invalid_category"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			mapError(context, tt.err)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("HTTP 状态码 = %d，期望 %d", recorder.Code, tt.wantStatus)
			}
			if !strings.Contains(recorder.Body.String(), `"error":"`+tt.wantCode+`"`) {
				t.Fatalf("错误响应未包含 %s：%s", tt.wantCode, recorder.Body.String())
			}
		})
	}
}
