package service

import (
	"context"
	"errors"

	v1 "helloworld/app/service/user/api/v1"
	"helloworld/app/service/user/internal/dao"
	"helloworld/app/service/user/internal/model"

	"google.golang.org/protobuf/types/known/emptypb"
)

// UserService 用户应用服务，实现 v1.UserServiceServer 接口。
type UserService struct {
	v1.UnimplementedUserServiceServer
	repo dao.UserRepository
}

// NewUserService 创建用户应用服务实例。
func NewUserService(repo dao.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// SayHello  greet 示例方法。
func (s *UserService) SayHello(ctx context.Context, req *v1.SayHelloRequest) (*v1.SayHelloReply, error) {
	return &v1.SayHelloReply{Message: "Hello, " + req.Name}, nil
}

// GetUser 按 ID 获取用户信息。
func (s *UserService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.GetUserReply, error) {
	if req.Id <= 0 {
		return nil, dao.ErrUserNotFound
	}
	user, err := s.repo.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertUserToDTO(user), nil
}

// ListUsers 列出所有用户。
func (s *UserService) ListUsers(ctx context.Context, empty *emptypb.Empty) (*v1.GetUsersResponse, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	dtos := make([]*v1.GetUserReply, len(users))
	for i, u := range users {
		dtos[i] = convertUserToDTO(u)
	}
	return &v1.GetUsersResponse{Items: dtos}, nil
}

// CreateUser 创建新用户。
func (s *UserService) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.GetUserReply, error) {
	if req.Username == "" {
		return nil, errors.New("username cannot be empty")
	}
	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return convertUserToDTO(user), nil
}

// UpdateUser 更新已有用户。
func (s *UserService) UpdateUser(ctx context.Context, req *v1.UpdateUserRequest) (*v1.GetUserReply, error) {
	user := &model.User{
		ID:       req.Id,
		Username: req.Username,
		Email:    req.Email,
	}
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}
	return convertUserToDTO(user), nil
}

// DeleteUser 按 ID 删除用户。
func (s *UserService) DeleteUser(ctx context.Context, req *v1.DeleteUserRequest) (*v1.DeleteUserReply, error) {
	if err := s.repo.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteUserReply{}, nil
}

// convertUserToDTO 将领域对象 DO 转换为 DTO。
func convertUserToDTO(u *model.User) *v1.GetUserReply {
	return &v1.GetUserReply{
		Id:       u.ID,
		Username: u.Username,
		Email:    u.Email,
	}
}
