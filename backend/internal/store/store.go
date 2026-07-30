package store

import "errors"

var (
	ErrNotFound          = errors.New("资源不存在")
	ErrInsufficientStock = errors.New("库存不足")
	ErrInvalidState      = errors.New("状态不允许当前操作")
)
