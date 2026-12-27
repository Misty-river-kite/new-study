package main

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"grpc-learning/gen/user"
)

func main() {
	//1.连接gRPC Server
	conn,err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	//2.创建客户端对象
	userClient := user.NewUserServiceClient(conn)

	//3.设置超时上下文
	ctx,cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	req := &user.GetUserRequest{
		UserId: 1001,
	}

	//4.调用远程方法
	resp,err := userClient.GetUser(ctx,req)
	if err != nil {
		panic(err)
	}

	//5.输出结果
	fmt.Println("服务端返回：")
	fmt.Println("消息：",resp.GetMessage())
	fmt.Println("用户ID：",resp.GetUser().GetId())
}