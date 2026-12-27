# gRPC 与 Protobuf 学习笔记（完整合集）

> 结合 `grpc-learning` 项目整理，采用与 `Kratos.md` 一致的笔记格式，保留代码模板与速记要点，可直接复制使用。

**官方中文文档**

- Protobuf 官方文档（中文）：<https://protobuf.dev/zh-cn/>
- Protobuf 语言指南（Proto3）：<https://protobuf.dev/zh-cn/programming-guides/proto3/>
- gRPC 官方文档：<https://grpc.io/docs/>
- gRPC Go 官方教程：<https://grpc.io/docs/languages/go/basics/>
- gRPC Go 快速开始：<https://grpc.io/docs/languages/go/quickstart/>
- gRPC 中文文档：<https://doc.grpc.io/>

**目录**

- 第一部分　gRPC 基础与项目结构
- 第二部分　Protobuf 深入
- 第三部分　代码生成与工程配置
- 第四部分　gRPC 服务端
- 第五部分　gRPC 客户端
- 第六部分　四种 RPC 通信模式
- 第七部分　Metadata、超时、拦截器与错误处理
- 第八部分　安全、反射与健康检查
- 第九部分　grpc-learning 项目完整剖析
- 第十部分　常见问题与复习重点

---

## 第一部分　gRPC 基础与项目结构

### 一、gRPC 是什么？

gRPC 是 Google 开源的高性能 RPC（Remote Procedure Call，远程过程调用）框架。

主要特点：
- 基于 HTTP/2 传输。
- 默认使用 Protobuf 作为接口定义语言（IDL）和序列化格式。
- 支持多种编程语言。
- 支持一元调用和流式调用。
- 支持拦截器、认证、负载均衡、超时控制等能力。

#### 1. RPC 是什么？

RPC 的目标是：像调用本地函数一样调用远程服务器上的函数。

```go
// 本地函数调用
resp, err := GetUser(ctx, req)

// 远程 RPC 调用
resp, err := client.GetUser(ctx, req)
```

调用形式很像本地方法，但底层实际发生了：
1. 客户端把请求序列化。
2. 通过 HTTP/2 发送给服务端。
3. 服务端反序列化并执行方法。
4. 服务端把响应序列化后返回。
5. 客户端反序列化得到响应。

#### 2. gRPC 与 HTTP + JSON 的区别

| 对比项 | gRPC | HTTP + JSON |
|---|---|---|
| 传输协议 | HTTP/2 | HTTP/1.1 或 HTTP/2 |
| 数据格式 | Protobuf（二进制） | JSON（文本） |
| 接口定义 | `.proto` 文件 | OpenAPI / 文档约定 |
| 代码生成 | 自动生成客户端和服务端代码 | 通常手写或依赖工具 |
| 性能 | 序列化体积小、效率高 | 可读性好，体积相对较大 |
| 流式通信 | 原生支持 | 需要额外实现 |
| 浏览器支持 | 需要 grpc-web 等方案 | 原生支持 |
| 调试便利性 | 需要 grpcurl 等工具 | 可用 curl / 浏览器 |

注意：gRPC 不是 HTTP 的替代品，它是在 HTTP/2 之上实现 RPC 语义的框架。

#### 3. gRPC 与 Kratos 的关系

Kratos 是一个微服务框架，同时支持 HTTP 和 gRPC。

- Kratos 的 gRPC 服务底层使用的就是 `google.golang.org/grpc`。
- Kratos 的 API 层同样使用 Protobuf 定义。
- 学懂 gRPC 和 Protobuf，有助于理解 Kratos 的 Server 层和 API 层。

---

### 二、grpc-learning 项目结构

```text
grpc-learning/
├── proto/
│   └── user.proto              # Protobuf 接口定义
├── gen/
│   └── user/
│       ├── user.pb.go          # message 生成代码
│       └── user_grpc.pb.go     # gRPC 客户端/服务端生成代码
├── server/
│   └── server.go               # gRPC 服务端
├── client/
│   └── client.go               # gRPC 客户端
├── go.mod
└── go.sum
```

#### 1. proto/

作用：定义通信协议。

包含：
- 请求结构 `message`
- 响应结构 `message`
- 服务定义 `service`
- RPC 方法 `rpc`

#### 2. gen/

作用：存放 `protoc` 生成的 Go 代码。

注意：生成代码不要手工修改，重新生成会覆盖。

#### 3. server/

作用：实现并启动 gRPC 服务端。

主要步骤：
1. 监听 TCP 端口。
2. 创建 gRPC Server。
3. 注册服务实现。
4. 启动服务。

#### 4. client/

作用：连接 gRPC 服务端并发起远程调用。

主要步骤：
1. 创建连接。
2. 创建客户端 Stub。
3. 构造请求。
4. 调用方法。
5. 处理响应。

---

### 三、一次 gRPC 调用的完整流程

```text
客户端
  ↓ 构造 Request
  ↓ Protobuf 序列化
  ↓ HTTP/2 发送
服务端
  ↓ HTTP/2 接收
  ↓ Protobuf 反序列化
  ↓ 路由到 UserService.GetUser
  ↓ 执行业务逻辑
  ↓ 构造 Response
  ↓ Protobuf 序列化
  ↓ HTTP/2 返回
客户端
  ↓ 反序列化 Response
  ↓ 得到 GetUserResponse
```

对应代码：

```go
// 客户端
resp, err := userClient.GetUser(ctx, &user.GetUserRequest{
    UserId: 1001,
})

// 服务端
func (s *UserServer) GetUser(
    ctx context.Context,
    req *user.GetUserRequest,
) (*user.GetUserResponse, error) {
    // 业务逻辑
}
```

---

### 四、grpc-learning 的依赖

`go.mod` 中的核心依赖：

```text
google.golang.org/grpc          # gRPC 运行时
google.golang.org/protobuf      # Protobuf 运行时
```

生成代码时还需要两个插件：

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

以及 `protoc` 编译器本身。

---

### 五、第一部分复习重点

必须掌握：

- gRPC 是什么。
- gRPC 与 HTTP + JSON 的区别。
- RPC 的基本概念。
- `proto`、`gen`、`server`、`client` 四个目录的作用。
- 一次 gRPC 调用的流程。

核心记忆：

`.proto` 定义接口，`protoc` 生成代码，服务端实现接口，客户端通过 Stub 调用。

第一部分完成。

---

## 第二部分　Protobuf 深入

### 一、Protobuf 是什么？

Protobuf（Protocol Buffers）是 Google 开发的数据序列化机制。

主要作用：
- 定义数据结构。
- 定义 RPC 服务接口。
- 序列化和反序列化数据。
- 通过插件生成多种语言的代码。

在 gRPC 项目中，`.proto` 文件同时承担两种职责：
1. 定义消息结构（message）。
2. 定义服务接口（service / rpc）。

---

### 二、Proto 文件基本结构

以 `proto/user.proto` 为例：

```protobuf
syntax = "proto3";

package user;

option go_package = "grpc-learning/gen/user;user";

// 用户信息
message User {
    int32 id = 1;
    string username = 2;
    string nickname = 3;
    int32 age = 4;
}

// 获取用户请求
message GetUserRequest {
    int32 user_id = 1;
}

// 获取用户响应
message GetUserResponse {
    User user = 1;
    string message = 2;
}

// 用户管理服务
service UserService {
    // 获取用户
    rpc GetUser (GetUserRequest) returns (GetUserResponse);
}
```

组成部分：

| 关键字 | 作用 |
|---|---|
| syntax | 指定 Proto 语法版本 |
| package | Proto 逻辑包名 |
| option go_package | 生成 Go 代码的导入路径和包名 |
| message | 定义数据结构 |
| service | 定义 RPC 服务 |
| rpc | 定义服务方法 |

---

### 三、syntax

```protobuf
syntax = "proto3";
```

- 必须是文件第一行非注释内容。
- 目前新项目通常使用 proto3。
- proto2 与 proto3 在默认值、required 等语法上有差异。

---

### 四、package

```protobuf
package user;
```

表示 Proto 的逻辑包名。

常见命名：

```protobuf
package user.v1;
package order.v1;
package product.v1;
```

作用：
- 避免不同服务的消息名冲突。
- 作为 gRPC 完整方法名的一部分。

例如：

```text
/user.UserService/GetUser
```

其中 `user` 来自 `package user;`，`UserService` 是服务名，`GetUser` 是方法名。

带版本的例子：

```text
/user.v1.UserService/GetUser
```

---

### 五、go_package

```protobuf
option go_package = "grpc-learning/gen/user;user";
```

格式：

```text
Go 导入路径;Go 包名
```

解析：

| 部分 | 值 | 含义 |
|---|---|---|
| 导入路径 | `grpc-learning/gen/user` | Go 代码中 import 的路径 |
| 包名 | `user` | 生成 Go 文件使用的 package 名 |

因此在 Go 中引用：

```go
import "grpc-learning/gen/user"

var req *user.GetUserRequest
```

注意：

- Proto 的 `package` 和 Go 的 `package` 不是一个概念。
- `go_package` 配置错误会导致生成路径或 import 路径错误。
- 如果 `gen` 目录代码报 import 错误，先检查 `go_package` 与 `go.mod` 的 module 名是否匹配。

---

### 六、message：定义数据结构

```protobuf
message User {
    int32 id = 1;
    string username = 2;
    string nickname = 3;
    int32 age = 4;
}
```

生成的 Go 结构大致为：

```go
type User struct {
    Id       int32
    Username string
    Nickname string
    Age      int32
}
```

#### 1. 字段命名规范

Proto 字段推荐使用 `snake_case`：

```protobuf
int32 user_id = 1;
string user_name = 2;
```

生成 Go 代码时自动转换为大驼峰：

```go
UserId   int32
UserName string
```

所以 Proto 中的 `user_id` 在 Go 中是 `UserId`，Getter 是 `GetUserId()`。

#### 2. 字段编号

```protobuf
string username = 2;
```

等号后的数字是字段编号。

注意：
- 不是字段值。
- 不是字段顺序。
- 用于 Protobuf 二进制编码。
- 同一 message 内不能重复。
- 已发布的字段编号不能随意修改。
- 删除字段时使用 `reserved` 保留编号和名称。

```protobuf
message User {
    reserved 5, 6;
    reserved "old_name";
}
```

字段编号范围：

| 范围 | 说明 |
|---|---|
| 1 ~ 15 | 编码只占 1 个字节，适合高频字段 |
| 16 ~ 2047 | 编码占 2 个字节 |
| 19000 ~ 19999 | Protobuf 内部保留，不能使用 |

#### 3. 常见数据类型

| Proto 类型 | Go 类型 | 说明 |
|---|---|---|
| double | float64 | 64 位浮点 |
| float | float32 | 32 位浮点 |
| int32 | int32 | 32 位有符号整数 |
| int64 | int64 | 64 位有符号整数 |
| uint32 | uint32 | 32 位无符号整数 |
| uint64 | uint64 | 64 位无符号整数 |
| sint32 | int32 | 适合负数较多场景 |
| sint64 | int64 | 适合负数较多场景 |
| fixed32 | uint32 | 固定 4 字节 |
| fixed64 | uint64 | 固定 8 字节 |
| bool | bool | 布尔 |
| string | string | UTF-8 字符串 |
| bytes | []byte | 字节数组 |

#### 4. repeated

表示重复字段，类似切片。

```protobuf
message UserList {
    repeated User users = 1;
    repeated string tags = 2;
}
```

生成：

```go
Users []*User
Tags  []string
```

#### 5. map

```protobuf
message UserMap {
    map<string, User> users = 1;
}
```

生成：

```go
Users map[string]*User
```

注意：map 的 key 只能是整数或字符串类型，不能是 float、bytes、message 等。

#### 6. enum

```protobuf
enum UserStatus {
    USER_STATUS_UNSPECIFIED = 0;
    USER_STATUS_ACTIVE = 1;
    USER_STATUS_DISABLED = 2;
}
```

生成：

```go
type UserStatus int32

const (
    UserStatus_USER_STATUS_UNSPECIFIED UserStatus = 0
    UserStatus_USER_STATUS_ACTIVE      UserStatus = 1
    UserStatus_USER_STATUS_DISABLED    UserStatus = 2
)
```

注意：
- 第一个枚举值必须为 0。
- 枚举名建议带前缀，避免同一 package 内冲突。
- 枚举值编号不能重复，除非启用 `allow_alias`。

#### 7. 嵌套 message

```protobuf
message GetUserResponse {
    message Extra {
        string source = 1;
    }

    User user = 1;
    Extra extra = 2;
}
```

Go 中为：

```go
type GetUserResponse struct {
    User  *User
    Extra *GetUserResponse_Extra
}
```

#### 8. oneof

表示多个字段中最多只有一个被设置。

```protobuf
message SearchRequest {
    oneof keyword {
        string name = 1;
        string phone = 2;
        int32 id = 3;
    }
}
```

Go 中为接口类型：

```go
type SearchRequest struct {
    Keyword isSearchRequest_Keyword
}
```

#### 9. optional

proto3 中默认字段都有默认值，不能直接用零值判断是否设置。

使用 `optional` 可以区分“未设置”和“设置为零值”：

```protobuf
message User {
    optional int32 age = 4;
}
```

Go 中生成指针类型：

```go
Age *int32
```

---

### 七、service 和 rpc

#### 1. service

```protobuf
service UserService {
}
```

表示一组 RPC 方法的集合。

#### 2. rpc

```protobuf
service UserService {
    rpc GetUser (GetUserRequest) returns (GetUserResponse);
}
```

含义：

客户端调用 `GetUser`，发送 `GetUserRequest`，服务端返回 `GetUserResponse`。

#### 3. 多个方法

```protobuf
service UserService {
    rpc GetUser (GetUserRequest) returns (GetUserResponse);
    rpc CreateUser (CreateUserRequest) returns (CreateUserResponse);
    rpc UpdateUser (UpdateUserRequest) returns (UpdateUserResponse);
    rpc DeleteUser (DeleteUserRequest) returns (DeleteUserResponse);
}
```

#### 4. rpc 声明位置

`rpc` 只能写在 `service` 内部。

`message` 不能写在 `service` 内部。

错误示例：

```protobuf
service UserService {
    message User {
        string name = 1;
    }
}
```

#### 5. import

多个 proto 文件之间可以互相引用：

```protobuf
import "user/user.proto";
```

使用 `google/protobuf` 内置类型：

```protobuf
import "google/protobuf/timestamp.proto";

message User {
    string name = 1;
    google.protobuf.Timestamp created_at = 2;
}
```

---

### 八、Protobuf 和 Go 结构体的关系

Proto：

```protobuf
message GetUserRequest {
    int32 user_id = 1;
}
```

生成后：

```go
type GetUserRequest struct {
    UserId int32
}
```

使用：

```go
req := &user.GetUserRequest{
    UserId: 1001,
}
```

读取：

```go
id := req.GetUserId()
```

生成代码提供 Getter 方法的原因：
- 对 nil 对象安全：`req.GetUserId()` 在 req 为 nil 时返回零值。
- 对嵌套对象方便：`resp.GetUser().GetNickname()` 不会因为中间为 nil 而 panic。

---

### 九、第二部分复习重点

必须掌握：

- Protobuf 的作用。
- `syntax`、`package`、`go_package`。
- `message`、字段编号、常见类型。
- `repeated`、`enum`、`map`、`oneof`、`optional`。
- `service`、`rpc`。
- Proto 与 Go 结构体的对应关系。
- 生成代码 Getter 的作用。

核心记忆：

`message` 定义数据结构，`service` 定义服务，`rpc` 定义远程方法，字段编号决定二进制编码。

第二部分完成。

---

## 第三部分　代码生成与工程配置

### 一、代码生成工具

gRPC Go 项目通常需要三类工具：

| 工具 | 作用 |
|---|---|
| protoc | Proto 编译器 |
| protoc-gen-go | 生成 message 对应的 Go 代码 |
| protoc-gen-go-grpc | 生成 gRPC 客户端和服务端代码 |

安装 Go 插件：

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

确认插件所在目录已加入 `PATH`，通常是：

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

检查：

```bash
protoc --version
which protoc-gen-go
which protoc-gen-go-grpc
```

---

### 二、生成命令

在项目根目录 `grpc-learning/` 下执行：

```bash
protoc --go_out=. \
       --go-grpc_out=. \
       proto/user.proto
```

或者指定生成目录：

```bash
protoc --proto_path=. \
       --go_out=. --go_opt=module=grpc-learning \
       --go-grpc_out=. --go-grpc_opt=module=grpc-learning \
       proto/user.proto
```

说明：

| 参数 | 作用 |
|---|---|
| `--proto_path` | Proto 搜索路径 |
| `--go_out` | `user.pb.go` 输出目录 |
| `--go_opt` | 传给 `protoc-gen-go` 的选项 |
| `--go-grpc_out` | `user_grpc.pb.go` 输出目录 |
| `--go-grpc_opt` | 传给 `protoc-gen-go-grpc` 的选项 |
| `module=grpc-learning` | 按 Go module 路径裁剪输出 |

生成结果：

```text
gen/user/
├── user.pb.go
└── user_grpc.pb.go
```

注意：具体生成到 `gen/user` 还是其他目录，由 `go_package` 和命令参数共同决定。

---

### 三、生成文件说明

#### 1. user.pb.go

由 `protoc-gen-go` 生成。

主要包含：
- `message` 对应的 Go 结构体。
- Getter 方法。
- Protobuf 反射与序列化描述符。
- 消息初始化与反射注册代码。

文件头示例：

```go
// Code generated by protoc-gen-go. DO NOT EDIT.
// source: user.proto
```

#### 2. user_grpc.pb.go

由 `protoc-gen-go-grpc` 生成。

主要包含：
- 客户端接口 `UserServiceClient`。
- 客户端实现 `userServiceClient`。
- 构造函数 `NewUserServiceClient`。
- 服务端接口 `UserServiceServer`。
- 兼容接口 `UnimplementedUserServiceServer`。
- 服务注册函数 `RegisterUserServiceServer`。
- 完整方法名常量。

常见片段：

```go
type UserServiceClient interface {
    GetUser(ctx context.Context, in *GetUserRequest, opts ...grpc.CallOption) (*GetUserResponse, error)
}
```

```go
func NewUserServiceClient(cc grpc.ClientConnInterface) UserServiceClient {
    return &userServiceClient{cc}
}
```

```go
type UserServiceServer interface {
    GetUser(context.Context, *GetUserRequest) (*GetUserResponse, error)
}
```

```go
func RegisterUserServiceServer(s grpc.ServiceRegistrar, srv UserServiceServer)
```

```go
const UserService_GetUser_FullMethodName = "/user.UserService/GetUser"
```

---

### 四、为什么要重新生成？

`.proto` 是源文件，`gen/` 下是生成结果。

以下情况必须重新生成：
- 新增或修改 `message`。
- 新增或修改 `rpc`。
- 修改字段类型或字段编号。
- 修改 `package` 或 `go_package`。
- 升级插件版本需要同步生成代码时。

不重新生成会导致：
- Go 代码中没有新字段。
- 客户端调用的方法不存在。
- 服务端接口与客户端不一致。

---

### 五、Buf（了解）

Kratos 项目常用 Buf 管理 Proto：

```bash
buf generate
```

Buf 通过 `buf.gen.yaml` 配置插件。

`grpc-learning` 项目目前使用 `protoc` 命令生成即可。

两者关系：

| 工具 | 特点 |
|---|---|
| protoc | 官方编译器，直接高效 |
| buf | 管理 Proto 依赖、lint、breaking change 检测与批量生成 |

---

### 六、第三部分复习重点

必须掌握：

- `protoc`、`protoc-gen-go`、`protoc-gen-go-grpc` 的分工。
- 生成命令及各参数含义。
- `user.pb.go` 与 `user_grpc.pb.go` 各自内容。
- 修改 Proto 后必须重新生成。

核心记忆：

`user.pb.go` 管消息，`user_grpc.pb.go` 管 RPC 客户端和服务端。

第三部分完成。

---

## 第四部分　gRPC 服务端

### 一、服务端启动四步

`server/server.go` 的基本流程：

1. 创建 TCP 监听器。
2. 创建 gRPC Server。
3. 注册服务。
4. 启动服务。

---

### 二、完整代码模板

```go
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
    // 让服务端兼容接口未来新增的方法
}

// 实现 GetUser 方法
func (s *UserServer) GetUser(
    ctx context.Context,
    req *user.GetUserRequest,
) (*user.GetUserResponse, error) {
    id := req.GetUserId()

    fmt.Println("收到用户查询请求，id：", id)

    u := &user.User{
        Id:       id,
        Username: "Tom",
        Nickname: "小明",
        Age:      18,
    }

    return &user.GetUserResponse{
        User:    u,
        Message: "查询成功",
    }, nil
}

func main() {
    // 1. 创建 TCP 监听器
    listener, err := net.Listen("tcp", ":50051")
    if err != nil {
        panic(err)
    }

    // 2. 创建 gRPC 服务
    grpcServer := grpc.NewServer()

    // 3. 注册用户服务
    user.RegisterUserServiceServer(
        grpcServer,
        &UserServer{},
    )

    fmt.Println("gRPC Server 启动，监听端口 50051")

    // 4. 启动服务
    err = grpcServer.Serve(listener)
    if err != nil {
        panic(err)
    }
}
```

---

### 三、关键点解析

#### 1. net.Listen

```go
listener, err := net.Listen("tcp", ":50051")
```

- 创建 TCP 监听器。
- `:50051` 表示监听本机所有地址的 50051 端口。
- 只监听本地可以写 `127.0.0.1:50051`。

#### 2. grpc.NewServer

```go
grpcServer := grpc.NewServer()
```

创建 gRPC 服务对象。

可传入 ServerOption，例如拦截器、TLS、反射等：

```go
grpcServer := grpc.NewServer(
    grpc.UnaryInterceptor(myInterceptor),
)
```

#### 3. 服务结构体

```go
type UserServer struct {
    user.UnimplementedUserServiceServer
}
```

要点：
- 必须实现 `user.UserServiceServer` 接口中的方法。
- 嵌入 `UnimplementedUserServiceServer` 可以让将来 Proto 新增方法时旧代码仍能编译通过。
- 调用未实现的方法会返回 `Unimplemented` 错误。

#### 4. 方法签名

```go
func (s *UserServer) GetUser(
    ctx context.Context,
    req *user.GetUserRequest,
) (*user.GetUserResponse, error)
```

| 参数 | 说明 |
|---|---|
| s | 当前服务对象 |
| ctx | 请求上下文，承载超时、取消、Metadata 等 |
| req | 客户端请求 |
| 返回值 | 响应和 error |

#### 5. 注册服务

```go
user.RegisterUserServiceServer(grpcServer, &UserServer{})
```

把服务实现注册到 gRPC Server，使客户端可以调用。

#### 6. Serve

```go
err = grpcServer.Serve(listener)
```

阻塞监听并处理客户端连接。

#### 7. 优雅关闭

```go
// 收到退出信号后
grpcServer.GracefulStop()
```

`GracefulStop` 会等待正在处理的请求结束再关闭。

---

### 四、服务端方法返回错误

```go
import (
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

func (s *UserServer) GetUser(
    ctx context.Context,
    req *user.GetUserRequest,
) (*user.GetUserResponse, error) {
    if req.GetUserId() <= 0 {
        return nil, status.Error(codes.InvalidArgument, "user_id 必须大于 0")
    }

    if req.GetUserId() == 9999 {
        return nil, status.Errorf(codes.NotFound, "用户 %d 不存在", req.GetUserId())
    }

    // ...
    return &user.GetUserResponse{}, nil
}
```

---

### 五、第四部分复习重点

必须掌握：

- 服务端启动四步。
- `UnimplementedUserServiceServer` 的作用。
- 服务方法签名。
- 注册函数的作用。
- `status.Error` 返回错误。

核心记忆：

监听端口、创建 Server、注册服务、Serve 启动。

第四部分完成。

---

## 第五部分　gRPC 客户端

### 一、客户端调用四步

1. 创建连接。
2. 创建客户端 Stub。
3. 构造请求与 Context。
4. 调用方法并处理响应。

---

### 二、完整代码模板

```go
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
    // 1. 连接 gRPC Server
    conn, err := grpc.NewClient(
        "localhost:50051",
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )
    if err != nil {
        panic(err)
    }
    defer conn.Close()

    // 2. 创建客户端
    userClient := user.NewUserServiceClient(conn)

    // 3. 设置超时
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // 4. 构造请求
    req := &user.GetUserRequest{
        UserId: 1001,
    }

    // 5. 调用远程方法
    resp, err := userClient.GetUser(ctx, req)
    if err != nil {
        panic(err)
    }

    // 6. 输出结果
    fmt.Println("服务端返回：")
    fmt.Println("消息：", resp.GetMessage())
    fmt.Println("用户ID：", resp.GetUser().GetId())
    fmt.Println("用户名：", resp.GetUser().GetUsername())
}
```

---

### 三、关键点解析

#### 1. grpc.NewClient

```go
conn, err := grpc.NewClient(
    "localhost:50051",
    grpc.WithTransportCredentials(insecure.NewCredentials()),
)
```

- 第一个参数是服务地址。
- `insecure.NewCredentials()` 表示不使用 TLS，仅适合本地开发。
- 新版本 gRPC 推荐使用 `grpc.NewClient`，不再推荐 `grpc.Dial` / `grpc.DialContext`。

#### 2. 创建 Stub

```go
userClient := user.NewUserServiceClient(conn)
```

`NewUserServiceClient` 由 `protoc-gen-go-grpc` 生成。

客户端通过它调用服务端方法，不需要手写网络代码。

#### 3. Context 超时

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
```

- 超时后请求自动取消。
- 必须 `defer cancel()`，避免资源泄漏。
- 调用链路上的服务端也能感知 ctx 取消。

#### 4. defer conn.Close

连接使用完必须关闭。

#### 5. 常见错误

编写客户端时容易因为自动补全误引入第三方同名包：

```go
import "github.com/go-openapi/runtime/client"
```

并错误地写成：

```go
resp, err := client.GetUser(ctx, req)
```

正确写法：

```go
import "grpc-learning/gen/user"

userClient := user.NewUserServiceClient(conn)
resp, err := userClient.GetUser(ctx, req)
```

`client` 是常用局部变量名，不能误用第三方库的同名包。`grpc-learning/client/client.go` 已按正确写法修正。

---

### 四、连接选项

常用 DialOption：

```go
grpc.NewClient(
    "localhost:50051",
    grpc.WithTransportCredentials(insecure.NewCredentials()),
    grpc.WithBlock(), // 注意：新版 NewClient 默认非阻塞，按需使用
)
```

| 选项 | 作用 |
|---|---|
| WithTransportCredentials | 配置传输安全凭据 |
| WithInsecure | 旧版不安全连接选项，建议改用 insecure.NewCredentials |
| WithUnaryInterceptor | 客户端一元拦截器 |
| WithChainUnaryInterceptor | 多个一元拦截器 |
| WithStreamInterceptor | 客户端流式拦截器 |
| WithDefaultCallOptions | 默认调用选项 |
| WithKeepaliveParams | 心跳保活 |
| WithMaxRecvMsgSize | 最大接收消息大小 |

---

### 五、调用选项

```go
resp, err := userClient.GetUser(ctx, req,
    grpc.WaitForReady(true),
    grpc.MaxCallRecvMsgSize(10*1024*1024),
)
```

| 选项 | 作用 |
|---|---|
| WaitForReady | 连接未就绪时等待而不是立即失败 |
| MaxCallRecvMsgSize | 设置单次接收最大字节数 |
| MaxCallSendMsgSize | 设置单次发送最大字节数 |

---

### 六、第五部分复习重点

必须掌握：

- 客户端调用四步。
- `grpc.NewClient` 与 `insecure.NewCredentials`。
- 生成客户端 Stub 的使用。
- Context 超时的作用与 `defer cancel`。
- `defer conn.Close()`。

核心记忆：

建连接、建 Stub、设超时、发请求、关连接。

第五部分完成。

---

## 第六部分　四种 RPC 通信模式

### 一、概述

gRPC 支持四种方法类型：

| 模式 | 关键字 | 说明 |
|---|---|---|
| 一元 RPC | 普通 rpc | 1 请求 1 响应 |
| 服务端流式 | `stream` 在 returns | 1 请求 N 响应 |
| 客户端流式 | `stream` 在参数 | N 请求 1 响应 |
| 双向流式 | 两边都有 `stream` | N 请求 N 响应 |

---

### 二、一元 RPC（Unary）

Proto：

```protobuf
rpc GetUser (GetUserRequest) returns (GetUserResponse);
```

服务端：

```go
func (s *UserServer) GetUser(
    ctx context.Context,
    req *user.GetUserRequest,
) (*user.GetUserResponse, error) {
    return &user.GetUserResponse{Message: "ok"}, nil
}
```

客户端：

```go
resp, err := userClient.GetUser(ctx, req)
```

这是最常用的模式，也是 `grpc-learning` 项目使用的模式。

---

### 三、服务端流式 RPC

服务端多次返回数据。

Proto：

```protobuf
rpc ListUsers (ListUsersRequest) returns (stream User);
```

服务端：

```go
func (s *UserServer) ListUsers(
    req *user.ListUsersRequest,
    stream user.UserService_ListUsersServer,
) error {
    for i := 1; i <= 3; i++ {
        err := stream.Send(&user.User{
            Id:       int32(i),
            Username: fmt.Sprintf("user%d", i),
        })
        if err != nil {
            return err
        }
    }
    return nil
}
```

客户端：

```go
stream, err := userClient.ListUsers(ctx, &user.ListUsersRequest{})
if err != nil {
    panic(err)
}
for {
    u, err := stream.Recv()
    if err == io.EOF {
        break
    }
    if err != nil {
        panic(err)
    }
    fmt.Println(u.GetUsername())
}
```

适用场景：列表查询、大结果集分块、实时推送。

---

### 四、客户端流式 RPC

客户端多次发送数据，服务端返回一个汇总结果。

Proto：

```protobuf
rpc UploadUsers (stream User) returns (UploadUsersResponse);
```

服务端：

```go
func (s *UserServer) UploadUsers(
    stream user.UserService_UploadUsersServer,
) error {
    count := 0
    for {
        u, err := stream.Recv()
        if err == io.EOF {
            return stream.SendAndClose(&user.UploadUsersResponse{
                Count: int32(count),
            })
        }
        if err != nil {
            return err
        }
        fmt.Println("收到用户：", u.GetUsername())
        count++
    }
}
```

客户端：

```go
stream, err := userClient.UploadUsers(ctx)
if err != nil {
    panic(err)
}
for i := 1; i <= 3; i++ {
    err = stream.Send(&user.User{
        Id:       int32(i),
        Username: fmt.Sprintf("user%d", i),
    })
    if err != nil {
        panic(err)
    }
}
resp, err := stream.CloseAndRecv()
if err != nil {
    panic(err)
}
fmt.Println("上传数量：", resp.GetCount())
```

适用场景：批量上传、日志上报、数据聚合。

---

### 五、双向流式 RPC

双方都可以连续收发。

Proto：

```protobuf
rpc Chat (stream ChatMessage) returns (stream ChatMessage);
```

服务端：

```go
func (s *UserServer) Chat(
    stream user.UserService_ChatServer,
) error {
    for {
        msg, err := stream.Recv()
        if err == io.EOF {
            return nil
        }
        if err != nil {
            return err
        }
        if err := stream.Send(msg); err != nil {
            return err
        }
    }
}
```

客户端：

```go
stream, err := userClient.Chat(ctx)
if err != nil {
    panic(err)
}

// 发送
err = stream.Send(&user.ChatMessage{Content: "hello"})
if err != nil {
    panic(err)
}

// 接收
resp, err := stream.Recv()
if err != nil {
    panic(err)
}
fmt.Println(resp.GetContent())
```

适用场景：聊天、实时协作、双向数据同步。

---

### 六、四种模式速记

```text
Unary：      req -> resp
ServerStream：req -> resp1, resp2, resp3...
ClientStream：req1, req2, req3... -> resp
BidiStream：  req1, resp1, req2, resp2...
```

---

### 七、第六部分复习重点

必须掌握：

- 四种 RPC 模式的 Proto 写法和 Go 调用方式。
- 服务端流式：`stream.Send` / 客户端 `stream.Recv` 直到 `io.EOF`。
- 客户端流式：客户端 `stream.Send` + `CloseAndRecv`，服务端 `stream.Recv` + `SendAndClose`。
- 双向流式：双方都是 `Send` / `Recv`。

第六部分完成。

---

## 第七部分　Metadata、超时、拦截器与错误处理

### 一、Metadata

Metadata 是 gRPC 中的键值对，类似 HTTP 请求头，用于传递非业务数据，例如 Token、TraceID。

#### 1. 客户端发送 Metadata

```go
import (
    "context"
    "google.golang.org/grpc/metadata"
)

md := metadata.Pairs(
    "authorization", "Bearer xxx",
    "x-request-id", "req-001",
)

ctx := metadata.NewOutgoingContext(context.Background(), md)
resp, err := userClient.GetUser(ctx, req)
```

追加已有 metadata：

```go
ctx = metadata.AppendToOutgoingContext(ctx,
    "authorization", "Bearer xxx",
)
```

#### 2. 服务端读取 Metadata

```go
import (
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/status"
)

func (s *UserServer) GetUser(
    ctx context.Context,
    req *user.GetUserRequest,
) (*user.GetUserResponse, error) {
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return nil, status.Error(codes.Unauthenticated, "没有认证信息")
    }

    values := md.Get("authorization")
    if len(values) == 0 {
        return nil, status.Error(codes.Unauthenticated, "没有 token")
    }

    token := values[0]
    fmt.Println("token:", token)

    return &user.GetUserResponse{Message: "ok"}, nil
}
```

#### 3. Metadata 规则

- key 会被转换为小写。
- key 只能由字母、数字、`-`、`_`、`.` 组成。
- 二进制值 key 需以 `-bin` 结尾。
- Metadata 不要放大量数据。

---

### 二、超时与取消

#### 1. 客户端设置超时

```go
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()

resp, err := userClient.GetUser(ctx, req)
```

#### 2. 服务端检查 Context

```go
func (s *UserServer) GetUser(
    ctx context.Context,
    req *user.GetUserRequest,
) (*user.GetUserResponse, error) {
    select {
    case <-ctx.Done():
        return nil, status.FromContextError(ctx.Err()).Err()
    case <-time.After(10 * time.Second):
        // 模拟耗时操作
    }

    return &user.GetUserResponse{}, nil
}
```

#### 3. 超时错误判断

```go
resp, err := userClient.GetUser(ctx, req)
if err != nil {
    st, ok := status.FromError(err)
    if ok && st.Code() == codes.DeadlineExceeded {
        fmt.Println("请求超时")
    }
}
```

---

### 三、错误处理

gRPC 使用 `status` 表示错误，`codes` 表示错误码。

#### 1. 服务端返回错误

```go
return nil, status.Error(codes.InvalidArgument, "参数错误")
```

带格式化：

```go
return nil, status.Errorf(codes.NotFound, "用户 %d 不存在", id)
```

#### 2. 客户端判断错误

```go
resp, err := userClient.GetUser(ctx, req)
if err != nil {
    st, ok := status.FromError(err)
    if ok {
        fmt.Println("code:", st.Code())
        fmt.Println("message:", st.Message())
        fmt.Println("details:", st.Details())
    }
    return
}
```

#### 3. 常用错误码

| Code | 数字 | 含义 |
|---|---|---|
| OK | 0 | 成功 |
| Canceled | 1 | 调用被取消 |
| Unknown | 2 | 未知错误 |
| InvalidArgument | 3 | 参数错误 |
| DeadlineExceeded | 4 | 超时 |
| NotFound | 5 | 未找到 |
| AlreadyExists | 6 | 已存在 |
| PermissionDenied | 7 | 无权限 |
| ResourceExhausted | 8 | 资源耗尽/限流 |
| FailedPrecondition | 9 | 前置条件失败 |
| Aborted | 10 | 并发冲突 |
| OutOfRange | 11 | 越界 |
| Unimplemented | 12 | 未实现 |
| Internal | 13 | 内部错误 |
| Unavailable | 14 | 服务不可用 |
| DataLoss | 15 | 数据丢失 |
| Unauthenticated | 16 | 未认证 |

#### 4. 错误码选择建议

| 场景 | 推荐错误码 |
|---|---|
| 参数不合法 | InvalidArgument |
| 未登录/Token 无效 | Unauthenticated |
| 已登录但无权限 | PermissionDenied |
| 查询对象不存在 | NotFound |
| 重复创建 | AlreadyExists |
| 请求超时 | DeadlineExceeded |
| 服务暂时不可用 | Unavailable |
| 业务内部异常 | Internal |

---

### 四、拦截器（Interceptor）

拦截器类似 HTTP 中间件，可以在 RPC 调用前后加入统一逻辑。

分为：
- 一元拦截器（UnaryInterceptor）
- 流式拦截器（StreamInterceptor）

#### 1. 服务端一元拦截器

```go
func AuthInterceptor(
    ctx context.Context,
    req interface{},
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (interface{}, error) {
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return nil, status.Error(codes.Unauthenticated, "缺少 metadata")
    }

    if len(md.Get("authorization")) == 0 {
        return nil, status.Error(codes.Unauthenticated, "缺少 token")
    }

    return handler(ctx, req)
}
```

注册：

```go
grpcServer := grpc.NewServer(
    grpc.UnaryInterceptor(AuthInterceptor),
)
```

多个拦截器：

```go
grpcServer := grpc.NewServer(
    grpc.ChainUnaryInterceptor(
        LoggingInterceptor,
        AuthInterceptor,
    ),
)
```

#### 2. 客户端一元拦截器

```go
func ClientInterceptor(
    ctx context.Context,
    method string,
    req, reply interface{},
    cc *grpc.ClientConn,
    invoker grpc.UnaryInvoker,
    opts ...grpc.CallOption,
) error {
    fmt.Println("调用方法：", method)
    return invoker(ctx, method, req, reply, cc, opts...)
}
```

使用：

```go
conn, err := grpc.NewClient(
    "localhost:50051",
    grpc.WithTransportCredentials(insecure.NewCredentials()),
    grpc.WithUnaryInterceptor(ClientInterceptor),
)
```

#### 3. 流式拦截器签名

服务端：

```go
func StreamInterceptor(
    srv interface{},
    ss grpc.ServerStream,
    info *grpc.StreamServerInfo,
    handler grpc.StreamHandler,
) error {
    return handler(srv, ss)
}
```

客户端：

```go
func ClientStreamInterceptor(
    ctx context.Context,
    desc *grpc.StreamDesc,
    cc *grpc.ClientConn,
    method string,
    streamer grpc.Streamer,
    opts ...grpc.CallOption,
) (grpc.ClientStream, error) {
    return streamer(ctx, desc, cc, method, opts...)
}
```

---

### 五、第七部分复习重点

必须掌握：

- Metadata 的发送与读取。
- Context 超时和取消。
- `status.Error` 与 `status.FromError`。
- 常见 gRPC 错误码。
- 一元拦截器的签名与注册。
- `ChainUnaryInterceptor` 链式注册。

核心记忆：

Metadata 传认证信息，Context 控超时，status 表错误，Interceptor 做统一处理。

第七部分完成。

---

## 第八部分　安全、反射与健康检查

### 一、TLS

本地开发可用明文：

```go
insecure.NewCredentials()
```

生产环境应使用 TLS。

#### 1. 服务端 TLS

```go
creds, err := credentials.NewServerTLSFromFile("server.crt", "server.key")
if err != nil {
    panic(err)
}

grpcServer := grpc.NewServer(grpc.Creds(creds))
```

#### 2. 客户端 TLS

```go
creds, err := credentials.NewClientTLSFromFile("server.crt", "localhost")
if err != nil {
    panic(err)
}

conn, err := grpc.NewClient(
    "localhost:50051",
    grpc.WithTransportCredentials(creds),
)
```

#### 3. 自签名证书

测试环境可以创建自定义 `tls.Config`：

```go
creds := credentials.NewTLS(&tls.Config{
    InsecureSkipVerify: true, // 仅测试环境
})
```

---

### 二、反射（Reflection）

开启反射后，`grpcurl` 等工具可以无需 proto 文件直接查看和调用服务。

服务端：

```go
import "google.golang.org/grpc/reflection"

func main() {
    grpcServer := grpc.NewServer()
    user.RegisterUserServiceServer(grpcServer, &UserServer{})

    reflection.Register(grpcServer)

    // ...
}
```

使用 grpcurl：

```bash
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50051 list user.UserService
grpcurl -plaintext -d '{"user_id": 1001}' \
    localhost:50051 user.UserService/GetUser
```

注意：生产环境通常关闭反射或限制访问。

---

### 三、健康检查

引入：

```bash
go get google.golang.org/grpc/health
```

服务端注册：

```go
import "google.golang.org/grpc/health"
import healthpb "google.golang.org/grpc/health/grpc_health_v1"

healthServer := health.NewServer()
healthpb.RegisterHealthServer(grpcServer, healthServer)
healthServer.SetServingStatus("user.UserService", healthpb.HealthCheckResponse_SERVING)
```

客户端检查：

```go
healthClient := healthpb.NewHealthClient(conn)
resp, err := healthClient.Check(ctx, &healthpb.HealthCheckRequest{
    Service: "user.UserService",
})
if err != nil {
    panic(err)
}
fmt.Println(resp.GetStatus())
```

用途：
- 配合 Kubernetes 存活/就绪探针。
- 配合负载均衡做健康探测。

---

### 四、第八部分复习重点

必须掌握：

- 本地明文与生产 TLS 的差异。
- `credentials.NewServerTLSFromFile` 与 `NewClientTLSFromFile`。
- Reflection 的作用与 `grpcurl` 基本用法。
- 健康检查的注册方式。

核心记忆：

本地明文，线上 TLS；调试开反射，上线配健康检查。

第八部分完成。

---

## 第九部分　grpc-learning 项目完整剖析

### 一、项目目标

实现一个最小的用户查询 gRPC 服务：

1. 客户端发送 `user_id`。
2. 服务端根据 ID 返回模拟用户信息。
3. 客户端打印结果。

---

### 二、proto/user.proto

```protobuf
syntax = "proto3";

package user;
option go_package = "grpc-learning/gen/user;user";

message User {
    int32 id = 1;
    string username = 2;
    string nickname = 3;
    int32 age = 4;
}

message GetUserRequest {
    int32 user_id = 1;
}

message GetUserResponse {
    User user = 1;
    string message = 2;
}

service UserService {
    rpc GetUser (GetUserRequest) returns (GetUserResponse);
}
```

关键点：
- `package user;` 决定完整方法名为 `/user.UserService/GetUser`。
- `go_package` 决定生成到 `grpc-learning/gen/user`，包名 `user`。
- `User` 被 `GetUserResponse` 嵌套引用。

---

### 三、生成代码

生成：

```bash
protoc --go_out=. \
       --go-grpc_out=. \
       proto/user.proto
```

生成后：

```text
gen/user/
├── user.pb.go
└── user_grpc.pb.go
```

`user_grpc.pb.go` 中关键定义：

```go
const UserService_GetUser_FullMethodName = "/user.UserService/GetUser"

type UserServiceClient interface {
    GetUser(ctx context.Context, in *GetUserRequest, opts ...grpc.CallOption) (*GetUserResponse, error)
}

type UserServiceServer interface {
    GetUser(context.Context, *GetUserRequest) (*GetUserResponse, error)
}

func RegisterUserServiceServer(s grpc.ServiceRegistrar, srv UserServiceServer)
```

---

### 四、服务端实现要点

```go
type UserServer struct {
    user.UnimplementedUserServiceServer
}
```

- 嵌入 `UnimplementedUserServiceServer` 是官方推荐做法。
- 实现 `GetUser` 方法。
- 不要修改 `gen/` 下的生成文件。
- 认证逻辑可放在拦截器或方法内部。

---

### 五、客户端实现要点

- 使用 `user.NewUserServiceClient(conn)` 创建 Stub。
- Context 必须设置合理的超时。
- 解析响应时使用 Getter 更安全：

```go
fmt.Println(resp.GetMessage())
fmt.Println(resp.GetUser().GetId())
fmt.Println(resp.GetUser().GetUsername())
fmt.Println(resp.GetUser().GetNickname())
```

- 当前 `client/client.go` 中误引入了 `github.com/go-openapi/runtime/client`，应移除并改用生成的 `user` 客户端。

---

### 六、运行方式

启动服务端：

```bash
cd /home/Mistyriver/new-study/week8/grpc-learning
go run ./server
```

另开终端启动客户端：

```bash
cd /home/Mistyriver/new-study/week8/grpc-learning
go run ./client
```

预期结果：

```text
服务端返回：
消息： 查询成功
用户ID： 1001
用户名： Tom
```

服务端输出：

```text
gRPC Server 启动，监听端口 50051
收到用户查询请求，id： 1001
```

生成 proto：

```bash
protoc --go_out=. --go-grpc_out=. proto/user.proto
```

整理依赖：

```bash
go mod tidy
```

---

### 七、完整调用链

```text
client.go
  ↓ grpc.NewClient("localhost:50051")
  ↓ user.NewUserServiceClient(conn)
  ↓ userClient.GetUser(ctx, req)
user_grpc.pb.go（客户端 Stub）
  ↓ 序列化 GetUserRequest
  ↓ HTTP/2 发送到 /user.UserService/GetUser
server.go（UserServer.GetUser）
  ↓ 反序列化
  ↓ 构造 GetUserResponse
  ↓ 序列化返回
user_grpc.pb.go（序列化/反序列化）
  ↓
客户端打印响应
```

---

### 八、第九部分复习重点

必须掌握：

- `grpc-learning` 项目文件职责。
- Proto 中 `package` 与 `go_package` 对生成代码的影响。
- 服务端和客户端如何通过生成代码对接。
- 完整调用链。
- 运行与生成命令。

核心记忆：

Proto 定协议，gen 出代码，server 写实现，client 拿 Stub 调。

第九部分完成。

---

## 第十部分　常见问题与复习重点

### 一、常见问题

#### 1. gRPC 和 HTTP 有什么区别？

gRPC 基于 HTTP/2，使用 Protobuf 和 RPC 模型；HTTP API 常用 JSON 和 REST 风格。

两者可以同时存在：内部服务间调用常用 gRPC，对外接口常用 HTTP。

#### 2. gRPC 为什么比 JSON 高效？

- Protobuf 是二进制格式，体积更小。
- 序列化/反序列化更快。
- HTTP/2 支持多路复用。
- 接口有强类型约束。

#### 3. 为什么服务端要嵌入 UnimplementedUserServiceServer？

为了向前兼容：Proto 新增 RPC 方法后，旧的服务实现也能编译通过，未实现的方法返回 `Unimplemented`。

#### 4. 为什么要重新生成代码？

`.proto` 是源文件，修改后 Go 代码不会自动变化，必须重新执行 `protoc`。

#### 5. 客户端报错 `unknown service` 是什么原因？

常见原因：
- 服务端没有注册对应的 Service。
- Proto 的 `package` 或 service 名不一致。
- 客户端连接的地址或端口不对。
- 使用了旧版本的生成代码。

#### 6. 客户端报错 `connection refused` 是什么原因？

- 服务端没有启动。
- 端口不一致。
- 地址错误。
- 防火墙或监听地址限制。

#### 7. 为什么本地要用 insecure.NewCredentials？

因为本地没有配置 TLS 证书。生产环境应使用 TLS，不要明文传输。

#### 8. 客户端为什么必须 defer cancel()？

及时释放 Context 关联的资源，避免超时定时器和 goroutine 泄漏。

#### 9. Proto 字段编号可以改吗？

不可以随意改。已发布的字段编号一旦变化会导致协议不兼容。

#### 10. go_package 写错会怎样？

生成文件位置不对，或者 import 路径无法解析，导致编译失败。

#### 11. 客户端 Stub 可以重复使用吗？

可以。`conn` 和由它创建的客户端 Stub 都是并发安全的，可复用。不要每次调用都新建连接。

#### 12. 一个 gRPC 连接可以调用多个服务吗？

可以。一个 `conn` 可以创建多个不同服务的客户端 Stub。

#### 13. Metadata 和业务 message 有什么区别？

Metadata 用于携带请求级非业务信息，如 Token、TraceID；业务数据放 message。

#### 14. gRPC 错误可以直接返回普通 error 吗？

可以返回普通 error，但客户端会被归类为 `Unknown`。生产代码应返回 `status.Error` 指定明确错误码。

#### 15. 服务端如何处理并发？

gRPC-Go 会为每个 RPC 启动 goroutine 处理。服务实现中访问共享数据时需要注意并发安全。

---

### 二、命令速查

安装插件：

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

生成代码：

```bash
protoc --go_out=. --go-grpc_out=. proto/user.proto
```

运行服务端：

```bash
go run ./server
```

运行客户端：

```bash
go run ./client
```

整理依赖：

```bash
go mod tidy
```

grpcurl（开启反射后）：

```bash
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext -d '{"user_id": 1001}' localhost:50051 user.UserService/GetUser
```

---

### 三、核心代码模板速查

#### 1. Proto 模板

```protobuf
syntax = "proto3";

package demo;

option go_package = "grpc-learning/gen/demo;demo";

message GetRequest {
    int32 id = 1;
}

message GetResponse {
    string message = 1;
}

service DemoService {
    rpc Get (GetRequest) returns (GetResponse);
}
```

#### 2. 服务端模板

```go
type DemoServer struct {
    demo.UnimplementedDemoServiceServer
}

func (s *DemoServer) Get(
    ctx context.Context,
    req *demo.GetRequest,
) (*demo.GetResponse, error) {
    return &demo.GetResponse{Message: "ok"}, nil
}

func main() {
    listener, err := net.Listen("tcp", ":50051")
    if err != nil {
        panic(err)
    }

    grpcServer := grpc.NewServer()
    demo.RegisterDemoServiceServer(grpcServer, &DemoServer{})

    if err := grpcServer.Serve(listener); err != nil {
        panic(err)
    }
}
```

#### 3. 客户端模板

```go
conn, err := grpc.NewClient(
    "localhost:50051",
    grpc.WithTransportCredentials(insecure.NewCredentials()),
)
if err != nil {
    panic(err)
}
defer conn.Close()

client := demo.NewDemoServiceClient(conn)

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

resp, err := client.Get(ctx, &demo.GetRequest{Id: 1})
if err != nil {
    st, _ := status.FromError(err)
    fmt.Println(st.Code(), st.Message())
    return
}
fmt.Println(resp.GetMessage())
```

---

### 四、复习重点清单

必须掌握：

- gRPC 基础概念与调用流程。
- Protobuf 语法：`syntax`、`package`、`go_package`、`message`、字段编号、`repeated`、`enum`、`oneof`、`optional`、`service`、`rpc`。
- protoc 与两个 Go 插件的安装和生成命令。
- `user.pb.go` 和 `user_grpc.pb.go` 的区别。
- gRPC 服务端四步启动流程。
- gRPC 客户端调用流程。
- `UnimplementedUserServiceServer` 的作用。
- 四种 RPC 通信模式。
- Metadata、Context 超时、拦截器。
- `status` 与 `codes` 错误处理。
- TLS、反射、健康检查的基本使用。

核心记忆：

Proto 定义协议，protoc 生成代码，服务端实现接口并注册，客户端通过 Stub 调用，Context 控生命周期，Metadata 传认证，status 表错误，Interceptor 做统一处理。

第十部分完成。

---

## 附：与 Kratos 笔记的对应关系

| gRPC 笔记内容 | Kratos 对应内容 |
|---|---|
| Proto 语法 | 第二部分 Protobuf 与 API 层 |
| 生成代码 | Buf / protoc 代码生成 |
| gRPC 服务端 | Server 层 gRPC 服务注册 |
| gRPC 客户端 | 服务间 gRPC 调用 |
| 拦截器 | Kratos Middleware |
| Metadata / Token | JWT 与身份认证 |
| 错误码 | Kratos errors / error reason |

学完本笔记后，再看 Kratos 的 gRPC Server 和 Service 层会更清晰。
