# gRPC 最小可运行 Demo（Go / Python / Java）

配合掘金博客《（二）什么是 protoc》的后续实践：**生成的代码具体怎么用**。

本 demo 只有一个 Go 服务端，Go、Python、Java 三种客户端都根据同一份 `user.proto` 调用它的 `GetUser` 接口。Go 客户端和服务端仍是两个独立的 Go module，各自拥有自己的 `go.mod`、`go.sum` 和生成代码。

## 目录结构

```
demo/
├── proto/user.proto              # 接口契约（唯一事实源）：GetUser 请求/响应 + UserService
│
├── server/                       # 唯一的服务端，监听 :50051
│   ├── go.mod / go.sum
│   ├── main.go                   # 实现 GetUser
│   └── gen/user/                 # Go 服务端生成代码，不要手改
│
├── client/                       # Go 客户端独立 module
│   ├── go.mod / go.sum
│   ├── main.go                   # 建连 → 创建 Stub → 调用 GetUser
│   └── gen/user/                 # Go 客户端生成代码，不要手改
│
├── pyclient/                     # Python 客户端
│   ├── requirements.txt          # grpcio、grpcio-tools、protobuf
│   ├── main.py                   # 调用 GetUser，超时 3 秒
│   ├── user_pb2.py               # 由 user.proto 生成，不要手改
│   └── user_pb2_grpc.py          # Python 客户端 Stub
│
├── javaclient/                   # Java 客户端（Java 17+、Maven）
│   ├── pom.xml                   # gRPC 依赖和 Protobuf 代码生成插件
│   └── src/main/java/example/grpcdemo/client/Client.java
│
└── README.md
```

> **为什么 client / server 各有一份 `gen`？**
> 两个 module 互不引用，各自只需要自己用到的生成代码。服务端用到的是 `UserServiceServer` / `RegisterUserServiceServer`，客户端用到的是 `UserServiceClient` / `NewUserServiceClient`，它们都由同一份 `.proto` 生成，只是各自保存在自己的 module 下。Java 的生成代码由 Maven 放到 `javaclient/target/generated-sources`，不需要手工维护。

## 运行

服务端只需启动一次，随后可以任选一种客户端调用。所有客户端正常调用后都输出：`Response: uid=10001 name=张三 age=18`。

### 1. 启动唯一的服务端

需要 Go 1.20+（本 demo 使用 `grpc.NewClient`，grpc-go >= 1.63）。

```powershell
cd D:\github\RPC\demo\server
go run .
# 输出：gRPC 服务已启动，监听 :50051
```

### 2. 任选客户端调用

Go 客户端：

```powershell
cd D:\github\RPC\demo\client
go run .
```

Python 客户端（首次运行先创建虚拟环境并安装依赖）：

```powershell
cd D:\github\RPC\demo\pyclient
py -3 -m venv .venv
.\.venv\Scripts\python.exe -m pip install -r requirements.txt
.\.venv\Scripts\python.exe main.py
```

Java 客户端（需要 JDK 17+ 和 Maven，首次运行会自动下载依赖并生成 Stub）：

```powershell
cd D:\github\RPC\demo\javaclient
mvn compile exec:java
```

> Go 的 client 和 server 是两个独立 module，不能在 demo 根目录使用 `go run ./server` / `go run ./client`，必须分别进入各自目录后执行 `go run .`。

## 重新生成代码

Go 代码生成前置：`protoc` 在 PATH 中，且 `protoc-gen-go`、`protoc-gen-go-grpc` 位于 `%GOPATH%\bin`（该目录也要在 PATH 中）。

由于 Go 的 client 和 server 是两个独立 module，`go_package` 不同，需要分别生成两次。`.proto` 文件里默认写的是 server 侧的 `go_package`，生成 client 代码时通过命令行参数 `M` 覆盖即可。

### 生成到 server

生成 `user.proto`：

```powershell
cd D:\github\RPC\demo\server
protoc -I ..\proto `
       --go_out=. `
       --go_opt=module=example.com/grpcdemo/server `
       --go-grpc_out=. `
       --go-grpc_opt=module=example.com/grpcdemo/server `
       user.proto
# 产物：server\gen\user\user.pb.go、user_grpc.pb.go
```

生成 `order.proto`：

```powershell
cd D:\github\RPC\demo\server
protoc -I ..\proto `
       --go_out=. `
       --go_opt=module=example.com/grpcdemo/server `
       --go-grpc_out=. `
       --go-grpc_opt=module=example.com/grpcdemo/server `
       order.proto
# 产物：server\gen\order\order.pb.go、order_grpc.pb.go
```

```text
# 两条命令参数含义相同，只是输入文件不同：
# 这条命令让 protoc 把 .proto 编译成 Go 消息代码（protoc-gen-go）和 Go gRPC 桩代码（protoc-gen-go-grpc），并借助 module=example.com/grpcdemo/server 这个参数，把生成文件放进当前 module 根目录下的 gen/<proto 包名>/ 里。
# protoc	Protobuf 编译器本体（只负责解析 + 调度插件，本身不生成 Go 代码）
# -I ..\proto	告诉 protoc 去哪个目录找 .proto 文件
# --go_out=. / --go-grpc_out=.	指定用哪个插件、产物根目录放哪，= 后面的 . 是产物根目录，即当前目录 demo\server；protoc 的约定：--<名字>_out 表示“去 PATH 里找一个叫 protoc-gen-<名字> 的可执行插件
# --go_opt=... / --go-grpc_opt=...	分别给上面两个插件传参
# user.proto / order.proto	要编译的输入文件（相对 -I 目录解析）
```

### 生成到 client

```powershell
cd D:\github\RPC\demo\client
protoc -I .. `
  --go_out=. `
  --go_opt=module=example.com/grpcdemo/client `
  --go_opt=Mproto/user.proto=example.com/grpcdemo/client/gen/user `
  --go-grpc_out=. `
  --go-grpc_opt=module=example.com/grpcdemo/client `
  --go-grpc_opt=Mproto/user.proto=example.com/grpcdemo/client/gen/user `
  ..\proto\user.proto
# 产物：client\gen\user\user.pb.go、user_grpc.pb.go
```

> 两次生成用的是同一份 `proto/user.proto`，但是命令不同，protoc 把同一份 user.proto 编译第二遍，这条命令和 server 那条结构完全相同，但多了M参数 + 改了go_opt的module值，其目的是为了覆盖 proto/user.proto文件中的go_package值

### 生成到 pyclient

先按上面的运行步骤安装 `requirements.txt`，然后执行：

```powershell
cd D:\github\RPC\demo\pyclient
.\.venv\Scripts\python.exe -m grpc_tools.protoc `
    -I..\proto --python_out=. --grpc_python_out=. ..\proto\user.proto
# 产物：pyclient\user_pb2.py、user_pb2_grpc.py
```

### 生成到 javaclient

无需手工执行 `protoc`。`mvn compile` 会通过 `protobuf-maven-plugin` 读取 `../proto/user.proto`，并在 `target/generated-sources/protobuf` 下生成 Java 消息和 Stub。

## 生成代码里的关键符号

| 符号 | 位置 | 作用 |
| --- | --- | --- |
| `UserService_GetUser_FullMethodName` | `*/gen/user/user_grpc.pb.go` | 运行时路径 `/user.UserService/GetUser` |
| `UserServiceServer` | server 侧 `user_grpc.pb.go` | 服务端接口，业务实现它 |
| `UnimplementedUserServiceServer` | server 侧 `user_grpc.pb.go` | 必须嵌入，保证向前兼容 |
| `RegisterUserServiceServer` | server 侧 `user_grpc.pb.go` | 把实现注册进 `grpc.Server` 的路由表 |
| `UserServiceClient` / `NewUserServiceClient` | client 侧 `user_grpc.pb.go` | 客户端 Stub |

## 两个服务分开部署时

- **契约共享**：服务 A 和服务 B 使用同一份 `user.proto`（字段编号、package、service 名必须一致），B 用自己的语言工具链生成客户端代码即可——本 demo 里 client / server 各自生成就是这种模式的缩影。
- **寻址**：B 通过 `grpc.NewClient("A的地址")` 连接，地址可以是固定 IP、DNS、K8s Service 或注册中心。
- **生产环境**：把 `insecure.NewCredentials()` 换成 TLS；用 `context.WithTimeout` 设置超时；错误用 `status.Error(codes.NotFound, "...")`。
- **调试**：服务端 `reflection.Register(s)` 后可用 `grpcurl` 免生成代码直接调用。
