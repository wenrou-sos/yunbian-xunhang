package store

import "errors"

var (
	ErrClosed          = errors.New("仓储已经关闭")
	ErrSchemaTooNew    = errors.New("数据文件模式版本高于应用支持版本")
	ErrInvalidSnapshot = errors.New("数据快照格式无效")
)
