// Package money 提供平台余额与最小单位之间的精确转换。
package money

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Scale 表示 1 平台余额对应的最小单位数量。
const Scale int64 = 100_000_000

// Parse 将最多 8 位小数的十进制金额解析为 int64 最小单位。
func Parse(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, errors.New("金额为空")
	}
	if strings.HasPrefix(raw, "-") {
		return 0, errors.New("金额不能为负数")
	}
	parts := strings.Split(raw, ".")
	if len(parts) > 2 {
		return 0, errors.New("金额格式错误")
	}
	whole := parts[0]
	if whole == "" {
		whole = "0"
	}
	wholeValue, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || wholeValue < 0 || wholeValue > (1<<63-1)/Scale {
		return 0, errors.New("金额超出范围")
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	if len(fraction) > 8 {
		return 0, errors.New("金额最多支持 8 位小数")
	}
	for _, ch := range fraction {
		if ch < '0' || ch > '9' {
			return 0, errors.New("金额格式错误")
		}
	}
	fraction += strings.Repeat("0", 8-len(fraction))
	fractionValue := int64(0)
	if fraction != "" {
		fractionValue, err = strconv.ParseInt(fraction, 10, 64)
		if err != nil {
			return 0, errors.New("金额格式错误")
		}
	}
	return wholeValue*Scale + fractionValue, nil
}

// Format 将最小单位格式化为不丢精度的十进制字符串。
func Format(units int64) string {
	sign := ""
	if units < 0 {
		sign = "-"
		units = -units
	}
	whole := units / Scale
	fraction := units % Scale
	if fraction == 0 {
		return fmt.Sprintf("%s%d", sign, whole)
	}
	fractionText := strings.TrimRight(fmt.Sprintf("%08d", fraction), "0")
	return fmt.Sprintf("%s%d.%s", sign, whole, fractionText)
}
