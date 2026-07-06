package dao

import (
	"fmt"
	"time"

	"github.com/google/wire"
	"github.com/jmoiron/sqlx"

	// 匿名引入 MySQL 驱动
	_ "github.com/go-sql-driver/mysql"
)

// ProviderSet 是 dao 层的 Wire 提供集。
var ProviderSet = wire.NewSet(
	NewDB,       // 1. 告诉 Wire 怎么生成数据库连接
	NewUserRepo, // 2. 告诉 Wire 怎么生成具体的仓储实现
	wire.Bind(new(UserRepository), new(*userRepo)), // 3. 接口绑定
)

// NewDB 初始化并返回底层的 sqlx.DB 连接池
func NewDB() (*sqlx.DB, func(), error) {
	dsn := "root:123456@tcp(127.0.0.1:3306)/kratos_user?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect mysql: %w", err)
	}

	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(100)
	db.SetConnMaxLifetime(time.Hour)

	cleanup := func() {
		fmt.Println("Closing sqlx MySQL connection...")
		_ = db.Close()
	}

	return db, cleanup, nil
}
