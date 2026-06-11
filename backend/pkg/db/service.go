package db

import (
	"gorm.io/gorm"

	"share-shop/pkg/sqlloader"
)

// ServiceConfig 描述一个微服务的全部持久化配置：DB 连接 + 命名 SQL 目录。
type ServiceConfig struct {
	SQLDir string `json:"sql_dir" yaml:"sql_dir"`
	DB     Config `json:"db" yaml:"db"`
}

// ServicePersistence 持有 gorm DB 与命名 SQL 表。
//
// 阶段 2 改造（audit 4.1-3）：去掉原 sync.Once 全进程单例，
// 改为普通结构体，由 wire 在每个进程里注入一次。
// 7 个服务各自独立构造，互不干扰。
type ServicePersistence struct {
	DB      *gorm.DB
	Queries map[string]string
}

// NewServicePersistence 从统一配置构造 ServicePersistence。
//
// 调用方通常是 wire 生成的 wire_gen.go；测试代码也可以直接 New。
func NewServicePersistence(cfg ServiceConfig) (*ServicePersistence, error) {
	gdb, err := NewDB(cfg.DB)
	if err != nil {
		return nil, err
	}

	queries, err := sqlloader.LoadSQLDir(cfg.SQLDir)
	if err != nil {
		return nil, err
	}

	return &ServicePersistence{DB: gdb, Queries: queries}, nil
}
