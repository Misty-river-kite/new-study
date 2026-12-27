package service

import (
	"context"
	v1 "kratos-user/api/user/v1"
	"kratos-user/internal/biz"
)

type UserService struct {
	v1.UnimplementedUserServiceServer
	//实现protobuf生成的gRPC服务接口所需的默认方法
	uc *biz.UserUsecase
}

func NewUserService(uc *biz.UserUsecase) *UserService {
	return &UserService{uc: uc}
}

func (s *UserService) RegisterUser(
	ctx context.Context,
	req *v1.RegisterRequest,
) (*v1.RegisterReply, error) {
	user := &biz.User{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
	}

	result, err := s.uc.Register(ctx, user)
	if err != nil {
		return nil, err
	}

	return &v1.RegisterReply{
		UserId:  result.ID.String(),
		Message: "注册成功",
	}, nil
}

func (s *UserService) LoginUser(
	ctx context.Context,
	req *v1.LoginRequest,
) (*v1.LoginReply, error) {
	token, err := s.uc.Login(
		ctx,
		req.Username,
		req.Password,
	)
	if err != nil {
		return nil, err
	}

	return &v1.LoginReply{
		Token:   token,
		Message: "登陆成功",
	}, nil
}
