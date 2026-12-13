package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"example.com/grpcdemo/client/gen/user"
)

func main() {
	// 1. 建立到服务端的长连接（HTTP/2）。这里用明文，仅限本地学习。
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer conn.Close()

	// 2. 使用连接创建客户端(Stub), Stub的意思是“残缺的、存根的”
	// 它是本地代码（Client）用来代理远程对象（Server）的“替身”
	client := user.NewUserServiceClient(conn)

	// 3. 创建上下文
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 4. 像调本地方法一样发起 RPC 调用，带上超时
	resp, err := client.GetUser(ctx, &user.GetUserRequest{Uid: 10001})
	if err != nil {
		log.Fatalf("调用失败: %v", err)
	}
	fmt.Printf("Response: uid=%d name=%s age=%d\n", resp.GetUid(), resp.GetName(), resp.GetAge())
}
