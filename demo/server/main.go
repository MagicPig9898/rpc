package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"

	"example.com/grpcdemo/server/gen/order"
	"example.com/grpcdemo/server/gen/user"
)

// userServer 实现了 user.UserServiceServer 接口。
// 嵌入 UnimplementedUserServiceServer 是为了“向前兼容”：
// 以后 .proto 增加新方法、重新生成代码后，这里不实现也不会编译失败。
type userServer struct {
	user.UnimplementedUserServiceServer
}

// GetUser 就是我们在 .proto 里声明的那个 rpc 方法的具体实现。
func (s *userServer) GetUser(ctx context.Context, req *user.GetUserRequest) (*user.GetUserResponse, error) {
	log.Printf("收到调用 uid=%d", req.GetUid())
	return &user.GetUserResponse{
		Uid:  req.GetUid(),
		Name: "张三",
		Age:  18,
	}, nil
}

// orderServer 实现了 order.OrderServiceServer 接口。
type orderServer struct {
	order.UnimplementedOrderServiceServer
}

// GetOrderByUser 是 order.proto 中 GetOrderByUser RPC 的具体实现。
func (s *orderServer) GetOrderByUser(ctx context.Context, req *order.GetOrderByUserRequest) (*order.GetOrderByUserResponse, error) {
	log.Printf("收到查询订单请求 uid=%d", req.GetUid())
	return &order.GetOrderByUserResponse{
		OrderId:     90001,
		Uid:         req.GetUid(),
		ProductName: "机械键盘",
		Count:       2,
		Status:      "已发货",
	}, nil
}

func main() {
	// 1. 监听端口（和 HTTP 服务一样，gRPC 最终也是监听 TCP 端口）
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("监听失败: %v", err)
	}

	// 2. 创建 gRPC 服务对象（相当于 http.NewServeMux + http.Server）
	s := grpc.NewServer()

	// 3. 注册服务
	// 说明：
	// user.RegisterUserServiceServer很明显就是protoc-gen-go-grpc 自动生成的注册函数
	// 1.编译时会做合法性检查，&userServer{}是否嵌入了user.UnimplementedUserServiceServer，
	// 	会检查是否对应实现了UserService下的接口，如果有某些接口没有实现，编译也能通过，只是调用时，
	//  会落到 UnimplementedUserServiceServer.GetUser，报 Unimplemented
	//  如果想严格检查所有接口都实现，嵌入的 UnimplementedUserServiceServer 换成 UnsafeUserServiceServer 就行
	// 2.等于做了路由，s监听运行了之后，凡是请求 "user.UserService" 下的接口，会分发到&userServer{}下的对应实现
	// 3.一个 grpc.Server 可以注册多个服务：每个服务各写一个实现结构体，并调用各自生成的 RegisterXxxServer
	user.RegisterUserServiceServer(s, &userServer{})
	order.RegisterOrderServiceServer(s, &orderServer{})

	// 4. s开始提供服务并阻塞（相当于 http.ListenAndServe）
	log.Println("gRPC 服务已启动，监听 :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("服务退出: %v", err)
	}
}
