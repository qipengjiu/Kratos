package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"helloworld/app/service/user/internal/model"

	"github.com/jmoiron/sqlx"
)

var (
	// ErrUserNotFound 表示按给定条件未找到用户。
	ErrUserNotFound = errors.New("user not found")

	// errDriverNotSupported 表示当前驱动暂不支持。
	errDriverNotSupported = fmt.Errorf("driver %s is not supported", "not_implemented")
)

// UserRepository 定义用户数据访问接口。
type UserRepository interface {
	Create(ctx context.Context, u *model.User) error
	Update(ctx context.Context, u *model.User) error
	List(ctx context.Context) ([]*model.User, error)
	Get(ctx context.Context, id int64) (*model.User, error)
	Delete(ctx context.Context, id int64) error
}

// userRepo 基于 sqlx 的 UserRepository 实现，提供用户数据的增删查改。
type userRepo struct {
	db *sqlx.DB
}

// NewUserRepo 返回基于 sqlx 的用户仓储实现
// 注意：入参需要加上 *sqlx.DB，由 wire 自动注入
func NewUserRepo(db *sqlx.DB) *userRepo {
	return &userRepo{
		db: db,
	}
}

// Create 持久化一个新用户并回填 ID
func (r *userRepo) Create(ctx context.Context, u *model.User) error {
	if u == nil {
		return errors.New("user is nil")
	}

	query := "INSERT INTO users (username, email) VALUES (?, ?)"

	// ExecContext 专门用于执行 INSERT/UPDATE/DELETE 等不需要返回结果集的 SQL
	result, err := r.db.ExecContext(ctx, query, u.Username, u.Email)
	if err != nil {
		return err
	}

	// 获取刚插入的自增 ID 并回填给 u
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = id

	return nil
}

// Update 根据 ID 更新已有用户
func (r *userRepo) Update(ctx context.Context, u *model.User) error {
	if u == nil || u.ID <= 0 {
		return ErrUserNotFound
	}

	query := "UPDATE users SET username = ?, email = ? WHERE id = ?"
	result, err := r.db.ExecContext(ctx, query, u.Username, u.Email, u.ID)
	if err != nil {
		return err
	}

	// 检查是否真的更新到了数据
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

// List 列出所有用户（简化版，无分页过滤）
func (r *userRepo) List(ctx context.Context) ([]*model.User, error) {
	// 初始化一个空切片，避免查不到数据时返回 nil 导致前端报错
	out := make([]*model.User, 0)

	query := "SELECT id, username, email FROM users"
	// SelectContext 会自动将多行结果集映射到 out 这个结构体切片中
	err := r.db.SelectContext(ctx, &out, query)
	if err != nil {
		return nil, err
	}

	return out, nil
}

// Get 按 ID 查询单个用户
func (r *userRepo) Get(ctx context.Context, id int64) (*model.User, error) {
	var u model.User

	query := "SELECT id, username, email FROM users WHERE id = ?"

	// GetContext 会自动将单行结果映射到 u 中
	err := r.db.GetContext(ctx, &u, query, id)
	if err != nil {
		// 判断是否是“查不到数据”的标准错误
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &u, nil
}

// Delete 按 ID 删除用户
func (r *userRepo) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM users WHERE id = ?"
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}
