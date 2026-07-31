package httpapi

import (
	"errors"
	"fmt"
	"testing"

	"github.com/DouDOU-start/airgate-market/internal/coreclient"
)

func TestShouldDiscardReservation(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "余额不足", err: &coreclient.Error{Status: 402, Code: "insufficient_balance"}, want: true},
		{name: "参数被拒绝", err: &coreclient.Error{Status: 400, Code: "invalid_request"}, want: true},
		{name: "包装后的明确拒绝", err: fmt.Errorf("扣款失败: %w", &coreclient.Error{Status: 409, Code: "conflict"}), want: true},
		{name: "Core 服务异常", err: &coreclient.Error{Status: 500, Code: "internal_error"}, want: false},
		{name: "网络异常", err: errors.New("连接超时"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldDiscardReservation(tt.err); got != tt.want {
				t.Fatalf("shouldDiscardReservation() = %v，期望 %v", got, tt.want)
			}
		})
	}
}
