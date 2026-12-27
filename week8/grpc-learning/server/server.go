package main

import (
	"context"
	"fmt"
	"net"

	"grpc-learning/gen/user"

	"google.golang.org/grpc"
)

// 定义用户服务结构体
type UserServer struct {
	user.UnimplementedUserServiceServer
	//让服务端兼容接口未来新增的方法
}

// 实现 GetUser 方法
func (s *UserServer) GetUser(
	//s：当前服务对象
	ctx context.Context,
	//ctx：控制请求生命周期，例如超时和取消
	req *user.GetUserRequest,
	//客户端发送的请求
) (*user.GetUserResponse, error) {

	//获取客户端传来的用户id
	id := req.GetUserId()

	fmt.Println("收到用户查询请求，id：", id)

	//模拟查询用户
	u := &user.User{
		Id:       id,
		Username: "Tom",
		Nickname: "小明",
		Age:      18,
	}

	//返回响应
	return &user.GetUserResponse{
		User: u,
		Message: "查询成功",
	},nil
}

func main() {
	//1.创建tcp监听器
	listener,err := net.Listen("tcp",":50051")
	if err != nil {
		panic(err)
	}

	//2.创建gRPC服务
	grpcServer := grpc.NewServer()

	//3.注册用户服务
	user.RegisterUserServiceServer(
		grpcServer,
		&UserServer{},
	)
	//让gRPC把服务注册到服务器上，允许客户端调用

	fmt.Println("gRPC Server启动，监听端口 50051")

	//4.启动服务
	err = grpcServer.Serve(listener)
	//监听并处理客户端连接
	if err != nil {
		panic(err)
	}
}