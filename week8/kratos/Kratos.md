# Kratos 学习笔记（完整合集）

> 由原先 13 份 Kratos 笔记（第一部分至第八部分，其中 4、5、6、7、8 各分上下两篇）合并而成，保留全部代码模板与速记要点，可直接复制使用。

**目录**

- 第一部分　基础与项目架构
- 第二部分　Protobuf 与 API 层
- 第三部分　Service 层深入学习
- 第四部分（上）　Biz 层基础与 Repository
- 第四部分（下）　用户业务与安全处理
- 第五部分（上）　Data 层基础与 Ent ORM
- 第五部分（下）　数据库连接与 Repository 实现
- 第六部分（上）　Wire 依赖注入基础
- 第六部分（下）　Wire 生成与项目启动
- 第七部分（上）　JWT 基础与 Token 生成
- 第七部分（下）　JWT 验证与身份认证
- 第八部分（上）　项目结构与请求流程
- 第八部分（下）　独立开发与项目实战

---

## 第一部分　基础与项目架构

### 一、Kratos 是什么？

Kratos 是一个使用 Go 语言开发的微服务框架。

主要用于构建：
- HTTP 服务
- gRPC 服务
- 微服务应用
- 后端 API
- 分布式系统

#### 1. Kratos 提供什么？

| 功能 | 作用 |
|---|---|
| HTTP | 提供 HTTP 服务 |
| gRPC | 提供 RPC 服务 |
| Protobuf | 定义接口和数据结构 |
| Middleware | 提供中间件机制 |
| Config | 管理项目配置 |
| Log | 日志记录 |
| Wire | 依赖注入 |
| Transport | 统一处理通信入口 |

#### 2. Kratos 与 Gin 的区别

Gin：
- 主要是 HTTP Web 框架。
- 提供路由、请求处理、中间件等功能。
- 适合构建 HTTP API。

Kratos：
- 面向微服务开发。
- 同时支持 HTTP 和 gRPC。
- 提供更完整的项目分层和依赖管理方式。

注意：Kratos 并不是 Gin 的简单替代品，两者的设计目标和项目组织方式不同。

---

### 二、Kratos 项目结构

以 kratos-user 为例：

```text
kratos-user/
├── api/
│   ├── todo/
│   └── user/
│       └── v1/
├── cmd/
│   └── kratos-user/
│       ├── main.go
│       ├── wire.go
│       └── wire_gen.go
├── configs/
└── internal/
    ├── biz/
    ├── conf/
    ├── data/
    ├── server/
    └── service/
```

#### 1. api/

作用：定义对外提供的 API。

主要包含：
- Protobuf 文件
- Request 请求结构
- Reply 响应结构
- RPC 服务定义
- HTTP 路由注解

#### 2. cmd/

作用：项目启动入口。

主要文件：
- main.go：启动程序。
- wire.go：声明依赖注入规则。
- wire_gen.go：Wire 自动生成的依赖组装代码。

#### 3. configs/

作用：存放项目配置。

例如：
- HTTP 端口
- gRPC 端口
- 数据库地址
- 数据库用户名
- 数据库密码

#### 4. internal/

作用：存放项目内部业务代码。

通常划分为：
- biz：业务逻辑。
- data：数据访问。
- service：服务处理。
- server：HTTP 和 gRPC 服务。
- conf：配置结构。

---

### 三、Kratos 分层架构

Kratos 常见的分层设计：

```text
客户端
  ↓
API
  ↓
Server
  ↓
Service
  ↓
Biz
  ↓
Data
  ↓
MySQL
```

#### 1. API 层

负责定义通信协议。

例如：

```protobuf
message RegisterRequest {
    string username = 1;
    string password = 2;
}
```

不负责：
- 密码验证
- 数据库操作
- 用户注册业务

#### 2. Server 层

负责：
- 创建 HTTP Server。
- 创建 gRPC Server。
- 注册服务和路由。
- 配置监听地址。
- 配置中间件。

例如：

```go
v1.RegisterUserServiceHTTPServer(srv, user)
```

这行代码将 UserService 注册到 HTTP 服务。

#### 3. Service 层

负责：
- 接收请求。
- 获取请求参数。
- 调用 Biz 层。
- 转换响应数据。
- 返回错误。

类似于 Gin 中的 Handler。

#### 4. Biz 层

负责真正的业务逻辑。

例如用户注册：

1. 检查参数。
2. 检查用户名是否重复。
3. 使用 bcrypt 加密密码。
4. 调用 Repository 保存用户。

Biz 不应该直接依赖 Ent 或 MySQL。

#### 5. Data 层

负责：
- 数据库操作。
- Redis 操作。
- 数据查询。
- 数据保存。
- Repository 接口实现。

例如：

```go
r.data.db.User.Create().
    SetUsername(user.Username).
    SetPassword(user.Password).
    Save(ctx)
```

---

### 四、一次注册请求的完整流程

客户端发送：

```json
{
    "username": "tom",
    "nickname": "Tom",
    "password": "123456"
}
```

请求经过：

1. HTTP Server 接收请求。
2. 路由找到 UserService。
3. Service 获取请求参数。
4. Service 调用 UserUsecase。
5. Biz 检查用户名是否重复。
6. Biz 加密密码。
7. Biz 调用 UserRepo。
8. Data 使用 Ent 操作数据库。
9. MySQL 保存用户。
10. Service 返回注册结果。

流程图：

```text
Apifox
  ↓
HTTP Server
  ↓
UserService
  ↓
UserUsecase
  ↓
UserRepo
  ↓
Ent
  ↓
MySQL
```

注意：
UserRepo 是接口，实际执行数据库操作的是 Data 层的实现。

---

### 五、为什么要分层？

假设所有代码都写在一个函数里：

```go
func RegisterUser() {
    // 接收请求
    // 检查参数
    // 查询数据库
    // 加密密码
    // 保存用户
    // 返回响应
}
```

会产生问题：

- 代码难以维护。
- 业务逻辑和数据库耦合。
- 不方便测试。
- 修改数据库可能影响业务代码。
- 多人协作容易冲突。

分层之后：

| 修改内容 | 主要修改位置 |
|---|---|
| 修改接口字段 | API |
| 修改 HTTP 路由 | Server / API |
| 修改业务规则 | Biz |
| 修改数据库操作 | Data |
| 修改请求响应处理 | Service |
| 修改依赖组装 | Wire |

---

### 六、核心设计思想：依赖抽象

Biz 不直接依赖具体数据库实现，而是依赖 Repository 接口。

例如：

```go
type UserRepo interface {
    Create(
        ctx context.Context,
        user *User,
    ) (*User, error)
}
```

Data 实现这个接口：

```go
type userRepo struct {
    data *Data
}
```

构造函数：

```go
func NewUserRepo(
    data *Data,
) biz.UserRepo {
    return &userRepo{
        data: data,
    }
}
```

这样 Biz 只需要知道 UserRepo 提供什么功能，不需要知道数据库内部如何实现。

这种思想属于依赖倒置原则（DIP）。

---

### 七、常见概念

| 名称 | 含义 |
|---|---|
| API | 对外接口定义 |
| Server | 网络服务入口 |
| Service | 请求处理层 |
| Biz | 业务逻辑层 |
| Usecase | 业务用例对象 |
| Repo | 数据仓库接口 |
| Data | 数据访问实现 |
| Ent | Go ORM 框架 |
| Wire | 依赖注入工具 |
| Middleware | 中间件 |
| Transport | 通信传输层 |

---

### 八、常见问题

#### 1. Service 和 Biz 有什么区别？

Service 负责处理请求。

Biz 负责处理业务规则。

#### 2. Biz 为什么不直接操作数据库？

为了降低业务逻辑和数据库实现之间的耦合。

#### 3. Data 为什么要实现接口？

让 Biz 依赖抽象，而不是依赖某种具体数据库。

#### 4. Wire 是什么？

Wire 是 Go 的依赖注入代码生成工具，负责自动组装各层对象。

#### 5. HTTP 和 gRPC 有什么区别？

HTTP 通常使用 JSON 等格式进行请求和响应。

gRPC 通常使用 Protobuf 作为数据格式，并基于 RPC 模型进行通信。

---

### 九、第一部分复习重点

必须掌握：

- Kratos 是什么。
- 项目主要目录的作用。
- API、Server、Service、Biz、Data 的区别。
- 一次 HTTP 请求的执行流程。
- Repository 接口的作用。
- 分层架构为什么能降低耦合。
- Wire 的基本用途。

核心记忆：

API 定义接口，Server 注册服务，Service 处理请求，Biz 处理业务，Data 操作数据，Wire 组装依赖。

第一部分完成。

---

## 第二部分　Protobuf 与 API 层

### 一、Protobuf 是什么？

Protobuf（Protocol Buffers）是 Google 开发的一种数据序列化机制。

主要作用：
- 定义数据结构。
- 定义 RPC 服务。
- 序列化和反序列化数据。
- 生成不同语言的代码。

在 Kratos 项目中，通常使用 `.proto` 文件定义 API。

例如：

```protobuf
syntax = "proto3";

package user.v1;

option go_package = "kratos-user/api/user/v1;v1";
```

---

### 二、Proto 文件基本结构

一个常见的 Proto 文件：

```protobuf
syntax = "proto3";

package user.v1;

option go_package = "kratos-user/api/user/v1;v1";

service UserService {
    rpc RegisterUser(
        RegisterRequest
    ) returns (
        RegisterReply
    );
}

message RegisterRequest {
    string username = 1;
    string password = 2;
}

message RegisterReply {
    string user_id = 1;
    string message = 2;
}
```

主要由以下部分组成：

| 关键字 | 作用 |
|---|---|
| syntax | 指定 Proto 语法版本 |
| package | Proto 包名 |
| option go_package | 生成 Go 代码的包路径 |
| service | 定义 RPC 服务 |
| rpc | 定义服务方法 |
| message | 定义数据结构 |

---

### 三、syntax

```protobuf
syntax = "proto3";
```

表示使用 Proto3 语法。

目前 Go 项目通常使用 Proto3。

---

### 四、package

```protobuf
package user.v1;
```

表示 Proto 文件所属的逻辑包。

一般采用：

```text
业务名称.版本号
```

例如：

```protobuf
package user.v1;
package order.v1;
package product.v1;
```

版本号的作用：

当 API 发生不兼容变化时，可以创建新版本，而不必直接破坏旧接口。

---

### 五、go_package

```protobuf
option go_package = "kratos-user/api/user/v1;v1";
```

格式：

```text
Go 导入路径;Go 包名
```

其中：

- `kratos-user/api/user/v1`：Go 导入路径。
- `v1`：生成代码使用的 Go 包名。

注意：

Proto 的 package 和 Go package 是两个不同概念。

---

### 六、message：定义数据结构

`message` 类似 Go 中的 struct。

Proto：

```protobuf
message User {
    string username = 1;
    string nickname = 2;
    int32 age = 3;
}
```

对应的 Go 结构大致为：

```go
type User struct {
    Username string
    Nickname string
    Age      int32
}
```

#### 1. 字段编号

```protobuf
string username = 1;
string nickname = 2;
```

等号后面的数字是字段编号。

注意：
- 字段编号不是字段值。
- 字段编号不是数组下标。
- 字段编号用于 Protobuf 二进制编码。
- 同一个 message 内不能重复使用字段编号。

字段编号一旦发布，不要随意修改或重复使用。

#### 2. 常见数据类型

| Proto 类型 | Go 类型 |
|---|---|
| string | string |
| bool | bool |
| int32 | int32 |
| int64 | int64 |
| uint32 | uint32 |
| uint64 | uint64 |
| float | float32 |
| double | float64 |
| bytes | []byte |

#### 3. repeated

表示重复字段，类似 Go 切片。

```protobuf
message UserList {
    repeated User users = 1;
}
```

生成的 Go 字段大致为：

```go
Users []*User
```

#### 4. enum

用于定义枚举。

```protobuf
enum UserStatus {
    USER_STATUS_UNSPECIFIED = 0;
    USER_STATUS_ACTIVE = 1;
    USER_STATUS_DISABLED = 2;
}
```

注意：
- 第一个枚举值必须为 0。
- 枚举值编号不能重复，除非显式启用允许别名。
- 枚举适合表示有限的状态集合。

---

### 七、service 和 rpc

#### 1. service

定义一个 RPC 服务。

```protobuf
service UserService {
}
```

可以理解为一组相关接口的集合。

#### 2. rpc

定义服务中的一个方法。

```protobuf
service UserService {
    rpc RegisterUser(
        RegisterRequest
    ) returns (
        RegisterReply
    );
}
```

含义：

客户端调用 RegisterUser，发送 RegisterRequest，服务端返回 RegisterReply。

#### 3. 多个 RPC 方法

```protobuf
service UserService {
    rpc RegisterUser(
        RegisterRequest
    ) returns (
        RegisterReply
    );

    rpc LoginUser(
        LoginRequest
    ) returns (
        LoginReply
    );
}
```

一个 Service 可以定义多个 RPC 方法。

---

### 八、HTTP 注解

Kratos 可以通过 HTTP 注解将 RPC 方法映射到 HTTP 路由。

需要导入：

```protobuf
import "google/api/annotations.proto";
```

示例：

```protobuf
rpc RegisterUser(
    RegisterRequest
) returns (
    RegisterReply
) {
    option (google.api.http) = {
        post: "/api/v1/users/register"
        body: "*"
    };
}
```

含义：

| 配置 | 作用 |
|---|---|
| post | 使用 POST 请求 |
| 路径 | 指定 HTTP URL |
| body: "*" | 整个 JSON 请求体映射到 Request |

其他常见 HTTP 注解：

```protobuf
option (google.api.http) = {
    get: "/api/v1/users/{user_id}"
};
```

```protobuf
option (google.api.http) = {
    put: "/api/v1/users/{user_id}"
    body: "*"
};
```

```protobuf
option (google.api.http) = {
    delete: "/api/v1/users/{user_id}"
};
```

常见映射：

| HTTP 方法 | 使用场景 |
|---|---|
| GET | 查询 |
| POST | 创建 |
| PUT | 更新 |
| PATCH | 部分更新 |
| DELETE | 删除 |

---

### 九、Protobuf 代码生成

编写 `.proto` 文件后，需要生成 Go 代码。

常用命令：

```bash
buf generate
```

Kratos 项目通常通过 `buf.gen.yaml` 配置生成插件。

常见生成文件：

```text
api/user/v1/
├── user.proto
├── user.pb.go
├── user_grpc.pb.go
└── user_http.pb.go
```

不同项目的生成配置可能不同，文件名也可能有所差异。

#### 1. user.pb.go

由 protoc-gen-go 生成。

主要包含：
- message 对应的 Go 结构体。
- 字段 Getter 方法。
- Protobuf 序列化相关代码。
- 描述符信息。

#### 2. user_grpc.pb.go

由 protoc-gen-go-grpc 生成。

主要包含：
- gRPC 客户端接口。
- gRPC 服务端接口。
- 服务注册函数。
- RPC 方法相关代码。

#### 3. user_http.pb.go

由 Kratos HTTP 插件生成。

主要包含：
- HTTP 路由注册。
- HTTP 请求处理。
- HTTP 与 RPC 方法之间的转换。

注意：具体生成哪些文件，取决于项目的 Buf 插件配置。

---

### 十、Protobuf 和 Go 结构体的关系

Proto：

```protobuf
message RegisterRequest {
    string username = 1;
    string password = 2;
}
```

生成后，可以在 Go 中使用：

```go
req := &v1.RegisterRequest{
    Username: "tom",
    Password: "123456",
}
```

获取字段：

```go
username := req.GetUsername()
password := req.GetPassword()
```

Protobuf 生成的结构体还提供 Getter 方法。

对于可能为空的对象，使用 Getter 通常更方便。

---

### 十一、常见问题

#### 1. message 能不能写在 service 里面？

不能。

`message` 应该在顶层定义，不能嵌套在 `service` 声明内部。

错误示例：

```protobuf
service UserService {
    message User {
        string name = 1;
    }
}
```

#### 2. 修改 Proto 后为什么要重新生成？

因为 `.proto` 是源文件，Go 代码是生成结果。

修改源文件后，需要重新生成代码，才能让 Go 项目使用新的定义。

#### 3. 为什么 go_package 很重要？

它决定生成 Go 文件所属的导入路径和包名。

配置错误可能导致生成文件位置或导入路径不正确。

#### 4. HTTP 注解是否意味着自动启动 HTTP 服务？

不是。

HTTP 注解定义路由映射，生成代码提供路由注册函数。

还需要在 Server 层调用注册函数。

#### 5. 字段编号可以随意改吗？

不可以。

已经发布的字段编号应该保持稳定。删除字段时，应考虑使用 reserved 保留旧编号和名称，避免后续误用。

---

### 十二、常用 Proto 模板

#### 1. 基础请求和响应

```protobuf
message CreateRequest {
    string name = 1;
}

message CreateReply {
    string id = 1;
    string message = 2;
}
```

#### 2. HTTP 接口模板

```protobuf
rpc Create(CreateRequest) returns (CreateReply) {
    option (google.api.http) = {
        post: "/api/v1/items"
        body: "*"
    };
}
```

#### 3. 查询接口模板

```protobuf
rpc Get(GetRequest) returns (GetReply) {
    option (google.api.http) = {
        get: "/api/v1/items/{id}"
    };
}
```

---

### 十三、第二部分复习重点

必须掌握：

- Protobuf 的作用。
- syntax、package、go_package。
- message 和字段编号。
- repeated 和 enum。
- service 和 rpc。
- HTTP 注解。
- buf generate 的作用。
- 三种常见生成文件的区别。
- 修改 Proto 后为什么要重新生成代码。

核心记忆：

`.proto` 定义数据结构和服务接口，Buf 调用代码生成插件，将其转换为 Go 代码以及 HTTP、gRPC 服务相关代码。

第二部分完成。

---

## 第三部分　Service 层深入学习

### 一、Service 层是什么？

Service 是 Kratos 项目中的请求处理层。

主要负责：
- 接收客户端请求。
- 获取请求参数。
- 调用 Biz 层处理业务。
- 将业务结果转换成 API 响应。
- 返回结果或错误。

可以类比 Gin 中的 Handler。

注意：
Service 不应该承担大量业务逻辑，也不应该直接操作数据库。

---

### 二、Service 文件结构

以用户服务为例：

```go
package service

import (
    "context"

    v1 "kratos-user/api/user/v1"
    "kratos-user/internal/biz"
)
```

常见组成：

1. 导入依赖。
2. 定义 Service 结构体。
3. 定义构造函数。
4. 定义接口处理方法。

---

### 三、结构体与 Service 对象

```go
type UserService struct {
    v1.UnimplementedUserServiceServer

    uc *biz.UserUsecase
}
```

逐个理解：

#### 1. UserService

这是一个结构体类型。

可以理解为用户服务对象的类型定义。

#### 2. UnimplementedUserServiceServer

这是 Protobuf gRPC 代码生成的结构体。

嵌入它可以提供未实现 RPC 方法的默认实现，使服务端在新增 RPC 方法时更容易保持兼容。

#### 3. uc

```go
uc *biz.UserUsecase
```

表示 UserService 内部保存了一个 UserUsecase 对象的指针。

它的作用是让 Service 能够调用 Biz 层。

例如：

```go
s.uc.Register(...)
```

其中：
- s：当前 UserService 对象。
- uc：UserService 的字段。
- Register：UserUsecase 的方法。

---

### 四、什么是指针？

Go 中：

```go
var a int = 10
var p *int = &a
```

含义：

- a 是一个 int 变量。
- &a 获取 a 的内存地址。
- p 是一个指针，保存 a 的地址。
- *p 可以访问该地址对应的值。

例如：

```go
fmt.Println(a)  // 10
fmt.Println(*p) // 10
```

#### 1. 为什么 Service 使用指针？

```go
uc *biz.UserUsecase
```

常见原因：

- 不需要复制整个对象。
- 多处使用同一个对象。
- 可以表示尚未初始化的对象（nil）。
- 对对象的修改可以被其他持有该指针的代码观察到。

注意：指针并不意味着一定会修改对象。

---

### 五、构造函数

```go
func NewUserService(
    uc *biz.UserUsecase,
) *UserService {
    return &UserService{
        uc: uc,
    }
}
```

这是创建 UserService 对象的函数。

拆开理解：

#### 1. 参数

```go
uc *biz.UserUsecase
```

创建 UserService 时，需要传入一个 UserUsecase 指针。

#### 2. 返回值

```go
*UserService
```

返回一个 UserService 指针。

#### 3. 创建对象

```go
&UserService{
    uc: uc,
}
```

创建结构体并返回其地址。

等价于：

```go
service := UserService{
    uc: uc,
}

return &service
```

#### 4. 为什么需要构造函数？

它统一了对象的创建方式。

调用：

```go
userService := NewUserService(userUsecase)
```

就能得到一个已经设置好依赖的 UserService。

---

### 六、方法接收者

Go 中可以给结构体定义方法。

例如：

```go
func (s *UserService) Hello() {
    fmt.Println("hello")
}
```

其中：

- func：定义函数或方法。
- (s *UserService)：方法接收者。
- Hello：方法名称。

`s` 表示当前 UserService 对象。

调用：

```go
userService.Hello()
```

#### 1. 为什么使用指针接收者？

```go
func (s *UserService) RegisterUser(...)
```

常见原因：

- 避免复制结构体。
- 多个方法共享同一个对象。
- 方法需要修改接收者字段时可以直接修改原对象。

#### 2. 值接收者和指针接收者

值接收者：

```go
func (s UserService) Hello() {
}
```

指针接收者：

```go
func (s *UserService) Hello() {
}
```

区别：

| 类型 | 接收的内容 |
|---|---|
| 值接收者 | 结构体的值副本 |
| 指针接收者 | 结构体的地址 |

---

### 七、RegisterUser 方法

典型代码：

```go
func (s *UserService) RegisterUser(
    ctx context.Context,
    req *v1.RegisterRequest,
) (*v1.RegisterReply, error) {

    user := &biz.User{
        Username: req.GetUsername(),
        Nickname: req.GetNickname(),
        Password: req.GetPassword(),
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
```

逐步理解：

#### 1. 方法参数

```go
ctx context.Context
```

请求上下文，传递取消信号、截止时间和请求范围内的数据。

```go
req *v1.RegisterRequest
```

客户端传来的注册请求。

#### 2. 创建业务对象

```go
user := &biz.User{
    Username: req.GetUsername(),
    Nickname: req.GetNickname(),
    Password: req.GetPassword(),
}
```

把 API 请求对象转换成 Biz 领域对象。

为什么不直接把 req 传给 Biz？

因为 API 数据结构属于通信层，Biz 应尽量不依赖 API 包。

#### 3. 调用 Biz

```go
result, err := s.uc.Register(ctx, user)
```

调用 UserUsecase 的 Register 方法。

#### 4. 错误处理

```go
if err != nil {
    return nil, err
}
```

如果业务处理失败，就返回错误，不继续组织成功响应。

#### 5. 返回响应

```go
return &v1.RegisterReply{
    UserId: result.ID.String(),
    Message: "注册成功",
}, nil
```

将 Biz 结果转换为 Protobuf 响应对象。

注意：不应该把密码哈希直接返回给客户端。

---

### 八、LoginUser 方法

```go
func (s *UserService) LoginUser(
    ctx context.Context,
    req *v1.LoginRequest,
) (*v1.LoginReply, error) {

    token, err := s.uc.Login(
        ctx,
        req.GetUsername(),
        req.GetPassword(),
    )

    if err != nil {
        return nil, err
    }

    return &v1.LoginReply{
        Token:   token,
        Message: "登录成功",
    }, nil
}
```

与注册方法相比：

- 注册接收用户信息。
- 登录接收用户名和密码。
- Biz 验证密码。
- Biz 生成 JWT。
- Service 将 Token 返回给客户端。

Service 不负责 JWT 的具体生成规则。

---

### 九、context.Context

这是 Go 后端非常重要的知识。

```go
func (s *UserService) RegisterUser(
    ctx context.Context,
    req *v1.RegisterRequest,
)
```

ctx 用于传递请求上下文。

常见用途：

1. 请求取消。
2. 超时控制。
3. 请求范围内的数据传递。
4. 跨层传递调用上下文。

例如：

```go
func (uc *UserUsecase) Register(
    ctx context.Context,
    user *User,
) (*User, error) {
    return uc.repo.Create(ctx, user)
}
```

为什么要一直传递 ctx？

因为请求可能已经被客户端取消，或者已经超过超时时间。

数据库操作可以通过 ctx 感知这些情况。

不要随意使用：

```go
context.Background()
```

替代正在处理的请求 ctx。

---

### 十、API 对象与 Biz 对象的区别

API：

```go
type RegisterRequest struct {
    Username string
    Nickname string
    Password string
}
```

Biz：

```go
type User struct {
    ID       uuid.UUID
    Username string
    Nickname string
    Password string
}
```

二者用途不同：

| API 对象 | Biz 对象 |
|---|---|
| 面向通信 | 面向业务 |
| 定义请求和响应 | 表示业务实体 |
| 由 Proto 生成 | 由开发者定义 |
| 可能随接口变化 | 尽量保持业务稳定 |

这就是为什么 Service 经常需要做对象转换。

---

### 十一、Service 层常见错误

#### 1. 忘记检查错误

错误：

```go
result, err := s.uc.Register(ctx, user)

return &v1.RegisterReply{
    UserId: result.ID.String(),
}, nil
```

如果 err 不为 nil，result 可能为空，继续访问可能引发 panic。

正确：

```go
if err != nil {
    return nil, err
}
```

#### 2. 把业务逻辑全部写进 Service

不推荐：

```go
// 在 Service 里查询用户名
// 在 Service 里加密密码
// 在 Service 里操作数据库
```

这些工作应该交给 Biz 和 Data。

#### 3. 返回密码

不要把包含密码哈希的 Biz.User 直接序列化返回。

应该使用不包含密码的 API 响应结构。

#### 4. 忘记注册 HTTP 服务

创建了 UserService，不代表 HTTP 路由自动注册。

还需要：

```go
v1.RegisterUserServiceHTTPServer(srv, user)
```

---

### 十二、Service 层通用模板

```go
type ItemService struct {
    v1.UnimplementedItemServiceServer
    uc *biz.ItemUsecase
}

func NewItemService(
    uc *biz.ItemUsecase,
) *ItemService {
    return &ItemService{
        uc: uc,
    }
}

func (s *ItemService) CreateItem(
    ctx context.Context,
    req *v1.CreateItemRequest,
) (*v1.CreateItemReply, error) {

    item, err := s.uc.Create(ctx, req.GetName())
    if err != nil {
        return nil, err
    }

    return &v1.CreateItemReply{
        Id: item.ID,
    }, nil
}
```

---

### 十三、第三部分复习重点

必须掌握：

- Service 的职责。
- 结构体和字段。
- 指针的基本概念。
- 构造函数的作用。
- 方法接收者。
- 值接收者与指针接收者。
- API 对象和 Biz 对象的区别。
- context.Context 的作用。
- 错误处理方式。
- Service 如何调用 Biz。

核心记忆：

Service 接收请求，转换数据，调用 Biz，处理错误，组织响应。它不应该直接操作数据库，也不应该承担核心业务规则。

第三部分完成。

---

## 第四部分（上）　Biz 层基础与 Repository

### 一、Biz 层是什么？

Biz 是 Business 的缩写，表示业务层。

主要负责：
- 业务规则。
- 数据校验。
- 业务流程组织。
- 调用 Repository。
- 处理业务错误。

例如用户注册：
1. 检查参数。
2. 检查用户名是否重复。
3. 加密密码。
4. 保存用户。

这些都属于 Biz 层的工作。

Biz 不应该直接依赖 Ent、MySQL 等具体数据库实现。

### 二、什么是领域模型？

领域模型是对业务中核心对象的抽象。

例如用户：

```go
type User struct {
    ID       uuid.UUID
    Username string
    Password string
    Nickname string
}
```

这个 User 表示业务中的用户，而不是 HTTP 请求或数据库表本身。

领域模型的特点：
- 表达业务概念。
- 不依赖具体传输协议。
- 不应直接依赖数据库 ORM。
- 可以包含业务需要的字段和规则。

注意：领域模型不一定与数据库表字段完全相同。

### 三、什么是 Usecase？

Usecase 表示一个业务用例。

例如：
- Register：注册用户。
- Login：用户登录。
- UpdateProfile：修改资料。
- ChangePassword：修改密码。

定义：

```go
type UserUsecase struct {
    repo UserRepo
}
```

其中：
- UserUsecase：用户业务用例对象。
- repo：保存 Repository 接口的字段。
- UserRepo：定义数据访问能力。

### 四、理解 uc.repo

```go
type UserUsecase struct {
    repo UserRepo
}
```

`repo` 是 UserUsecase 的一个字段。

构造函数：

```go
func NewUserUsecase(
    repo UserRepo,
) *UserUsecase {
    return &UserUsecase{
        repo: repo,
    }
}
```

调用：

```go
uc := NewUserUsecase(userRepo)
```

现在：

```go
uc.repo
```

就表示 UserUsecase 对象内部保存的 Repository。

因此：

```go
uc.repo.Create(ctx, user)
```

含义是：通过 UserUsecase 保存的 Repository，调用 Create 方法。

### 五、Repository 接口是什么？

Repository 通常翻译为仓库或数据仓库。

它负责定义业务层需要的数据操作能力。

例如：

```go
type UserRepo interface {
    Create(
        context.Context,
        *User,
    ) (*User, error)

    FindByUsername(
        context.Context,
        string,
    ) (*User, error)

    FindByID(
        context.Context,
        uuid.UUID,
    ) (*User, error)

    Update(
        context.Context,
        *User,
    ) (*User, error)
}
```

这里定义的是接口，不是具体实现。

它只规定：
- 必须有哪些方法。
- 方法接收什么参数。
- 方法返回什么结果。

它不规定：
- 使用 MySQL 还是 PostgreSQL。
- 使用 Ent 还是 GORM。
- SQL 具体怎么写。

### 六、Go 接口的特点

Go 使用隐式接口实现机制。

例如：

```go
type UserRepo interface {
    Create(ctx context.Context, user *User) (*User, error)
}
```

某个结构体只要实现了这个接口要求的所有方法，就自动实现了该接口。

不需要显式声明：

```go
implements UserRepo
```

例如：

```go
type userRepo struct {
    data *Data
}
```

只要它拥有符合要求的 Create 方法，就实现了 UserRepo。

### 七、Data 如何实现 Repository？

Data 层定义：

```go
type userRepo struct {
    data *Data
}
```

构造函数：

```go
func NewUserRepo(
    data *Data,
) biz.UserRepo {
    return &userRepo{
        data: data,
    }
}
```

注意返回类型：

```go
biz.UserRepo
```

虽然实际返回的是：

```go
&userRepo{data: data}
```

但它可以赋值给 UserRepo 接口变量，因为 userRepo 实现了接口要求的方法。

推荐增加编译期检查：

```go
var _ biz.UserRepo = (*userRepo)(nil)
```

这句话用于让编译器检查 userRepo 是否实现了 UserRepo。

### 八、依赖倒置原则（DIP）

这是 Biz 和 Data 之间最重要的设计思想。

错误设计：

```text
Biz
 ↓
MySQL 实现
```

Biz 直接依赖具体数据库代码。

更合理的设计：

```text
Biz
 ↓
UserRepo 接口
 ↑
Data 实现
```

Biz 依赖抽象接口，Data 实现接口。

这样更换数据库时，可以主要修改 Data 层。

这就是依赖倒置原则的核心思想。

### 九、UserUsecase 构造函数

```go
type UserUsecase struct {
    repo UserRepo
}

func NewUserUsecase(
    repo UserRepo,
) *UserUsecase {
    return &UserUsecase{
        repo: repo,
    }
}
```

调用过程：

1. Data 创建 userRepo。
2. Wire 将 userRepo 作为 UserRepo 传入。
3. NewUserUsecase 创建 UserUsecase。
4. UserUsecase 保存 repo。
5. Service 获得 UserUsecase。

这就是依赖注入的基础。

### 十、上半部分复习重点

必须掌握：
- Biz 的职责。
- 领域模型是什么。
- Usecase 的作用。
- Repository 接口是什么。
- Go 隐式接口实现机制。
- `uc.repo` 的含义。
- Data 如何实现 Biz 接口。
- 依赖倒置原则。

核心记忆：

Biz 定义业务规则和 Repository 接口，Data 实现接口。Biz 依赖抽象，不依赖具体数据库。

---

## 第四部分（下）　用户业务与安全处理

### 一、用户注册 Register

注册通常包含四个步骤：

1. 检查用户名和密码。
2. 查询用户名是否已经存在。
3. 对密码进行哈希加密。
4. 调用 Repository 保存用户。

基本模板：

```go
func (uc *UserUsecase) Register(
    ctx context.Context,
    user *User,
) error {
    // 1. 参数校验
    if user.Username == "" ||
        user.Password == "" {
        return ErrUserInvalidArgument
    }

    // 2. 检查用户名
    _, err := uc.repo.FindByUsername(
        ctx,
        user.Username,
    )
    if err == nil {
        return ErrUserAlreadyExists
    }
    if !errors.Is(err, ErrUserNotFound) {
        return err
    }

    // 3. 密码哈希
    hash, err := bcrypt.GenerateFromPassword(
        []byte(user.Password),
        bcrypt.DefaultCost,
    )
    if err != nil {
        return err
    }

    user.Password = string(hash)

    // 4. 保存用户
    _, err = uc.repo.Create(ctx, user)
    return err
}
```

注意：这里假设 Repository 在用户不存在时返回 `ErrUserNotFound`。如果查询出现数据库连接错误等其他错误，不能当成用户不存在处理。

### 二、为什么密码不能明文保存？

错误做法：

```go
user.Password = "123456"
```

这样数据库中就会直接保存用户密码。

正确做法是使用 bcrypt：

```go
hash, err := bcrypt.GenerateFromPassword(
    []byte(password),
    bcrypt.DefaultCost,
)
```

bcrypt 会生成密码哈希。

保存：

```go
user.Password = string(hash)
```

注意：bcrypt 是哈希算法，不是可以还原原密码的加密算法。

### 三、登录 Login

登录流程：

1. 根据用户名查询用户。
2. 比较输入密码和数据库中的哈希。
3. 验证成功后生成 Token。
4. 返回 Token。

密码比较：

```go
err := bcrypt.CompareHashAndPassword(
    []byte(user.Password),
    []byte(password),
)

if err != nil {
    return "", ErrUserPasswordWrong
}
```

这里：
- 第一个参数：数据库中保存的密码哈希。
- 第二个参数：用户输入的原始密码。

不能直接比较两个字符串，因为哈希结果不是原始密码。

### 四、JWT Token

JWT 是一种常见的身份凭证格式。

通常由三部分组成：

```text
Header.Payload.Signature
```

分别表示：
- Header：签名算法等信息。
- Payload：用户 ID、过期时间等声明。
- Signature：签名。

生成 Token 的基本思路：

```go
claims := jwt.MapClaims{
    "user_id": userID,
    "exp": time.Now().Add(
        24 * time.Hour,
    ).Unix(),
}

token := jwt.NewWithClaims(
    jwt.SigningMethodHS256,
    claims,
)

signed, err := token.SignedString(
    []byte(secret),
)
```

其中：
- `user_id`：用户身份标识。
- `exp`：Token 过期时间。
- `HS256`：一种 HMAC SHA-256 签名算法。
- `secret`：服务端签名密钥。

注意：JWT 的 Payload 默认只是编码，不是加密，不要放密码等敏感信息。

### 五、Biz 层错误处理

可以定义业务错误：

```go
var (
    ErrUserNotFound = errors.New(
        "user not found",
    )

    ErrUserAlreadyExists = errors.New(
        "user already exists",
    )

    ErrUserInvalidArgument = errors.New(
        "invalid user argument",
    )

    ErrUserPasswordWrong = errors.New(
        "wrong password",
    )
)
```

不同错误代表不同业务情况。

例如：
- 用户不存在。
- 用户名重复。
- 参数错误。
- 密码错误。

Service 层可以将这些错误转换为适当的 API 错误码，例如 NotFound、Conflict、BadRequest 或 Unauthorized。

不要把所有错误都转换成同一个错误，否则客户端无法正确判断问题。

### 六、ProviderSet

每一层通常都会定义 ProviderSet。

Biz：

```go
var ProviderSet = wire.NewSet(
    NewTodoUsecase,
    NewUserUsecase,
)
```

Data：

```go
var ProviderSet = wire.NewSet(
    NewData,
    NewTodoRepo,
    NewUserRepo,
)
```

Service：

```go
var ProviderSet = wire.NewSet(
    NewTodoService,
    NewUserService,
)
```

ProviderSet 的作用是告诉 Wire：

“这一层有哪些构造函数可以用来创建对象。”

### 七、常见错误

#### 1. 把数据库操作写进 Biz

不推荐：

```go
db.Query(...)
```

Biz 应该调用 Repository 接口。

#### 2. 密码明文保存

不推荐：

```go
user.Password = password
```

应该先使用 bcrypt 哈希。

#### 3. 直接比较密码

不推荐：

```go
if inputPassword == user.Password
```

应该使用 `bcrypt.CompareHashAndPassword`。

#### 4. 忽略错误

不推荐：

```go
user, _ := uc.repo.FindByUsername(
    ctx,
    username,
)
```

应该判断错误类型。

#### 5. 把所有查询错误当作用户不存在

数据库连接失败不等于用户不存在。必须区分错误。

### 八、Biz 层开发模板

以后开发新的业务模块，可以按照下面的顺序：

1. 定义业务结构体。
2. 定义 Repository 接口。
3. 定义 Usecase 结构体。
4. 编写构造函数。
5. 编写业务方法。
6. 定义必要的业务错误。
7. 在 ProviderSet 中注册构造函数。

### 九、本部分复习清单

- [ ] 理解 Register 的业务流程。
- [ ] 理解 bcrypt 哈希和密码比较。
- [ ] 理解 Login 的业务流程。
- [ ] 理解 JWT 的基本结构。
- [ ] 知道 JWT 签名密钥不能随意泄露。
- [ ] 理解业务错误的作用。
- [ ] 理解 ProviderSet 的作用。
- [ ] 能够独立写出简单的 UserUsecase。

**核心记忆：Biz 负责业务规则，Repository 负责抽象数据访问，Data 负责具体数据库操作。**

---

## 第五部分（上）　Data 层基础与 Ent ORM

### 一、Data 层是什么？

Data 是数据层，负责与外部数据源交互。

主要工作：
- 连接数据库。
- 执行增删改查。
- 实现 Biz 层定义的 Repository 接口。
- 将数据库模型转换为业务模型。
- 管理数据库连接和资源。

简单理解：

```text
Biz：需要什么数据
Data：去哪里获取数据，如何获取
```

Biz 不关心具体使用什么数据库，Data 负责具体实现。

### 二、什么是 ORM？

ORM 全称 Object Relational Mapping，中文叫对象关系映射。

它的作用是将 Go 语言中的结构体与数据库中的表对应起来。

例如数据库有一张 users 表：

| 数据库字段 | Go 字段 |
|---|---|
| id | ID |
| username | Username |
| password | Password |
| nickname | Nickname |

使用 ORM 后，可以通过 Go 代码操作数据库，不必每次手写 SQL。

常见 Go ORM：
- Ent
- GORM
- Bun

本项目使用 Ent。

### 三、Ent 是什么？

Ent 是 Go 语言的实体框架（ORM）。

它有几个特点：
- 使用 Go 代码定义数据库结构。
- 自动生成数据库操作代码。
- 支持类型安全查询。
- 支持 Schema 管理和迁移。

Ent 的基本工作流程：

```text
编写 Schema
    ↓
执行代码生成
    ↓
生成 Ent 客户端和模型
    ↓
使用 Go 代码操作数据库
```

### 四、Schema 是什么？

Schema 可以理解为数据库表的结构定义。

例如：

```go
type User struct {
    ent.Schema
}
```

这表示定义一个名为 User 的数据库实体。

字段定义：

```go
func (User) Fields() []ent.Field {
    return []ent.Field{
        field.String("username").NotEmpty().Unique(),
        field.String("password").NotEmpty(),
        field.String("nickname").Default(""),
    }
}
```

含义：

- `field.String`：定义字符串字段。
- `NotEmpty()`：不允许为空字符串。
- `Unique()`：字段值必须唯一。
- `Default("")`：默认值为空字符串。

注意：字段约束最终还需要通过 Ent 生成和数据库迁移落实。

### 五、Mixin 是什么？

Mixin 可以理解为一组可复用的字段或 Schema 配置。

例如项目中的 User：

```go
func (User) Mixin() []ent.Mixin {
    return []ent.Mixin{
        IDMixin{},
        TimeMixin{},
    }
}
```

它表示 User 复用两个 Mixin。

本项目中：

- `IDMixin`：提供 UUID 类型的 ID。
- `TimeMixin`：提供创建时间、更新时间等字段。

这样就不用在每张表中重复定义这些字段。

### 六、生成 Ent 代码

修改 Schema 后，需要重新生成代码：

```bash
go generate ./internal/data/ent
```

生成后，Ent 会根据 Schema 创建对应的代码。

例如：

```text
internal/data/ent/
├── client.go
├── user.go
├── todo.go
├── user/
├── todo/
└── schema/
    ├── user.go
    └── todo.go
```

其中：
- `schema/`：自己编写的结构定义。
- `client.go`：数据库客户端。
- `user.go`：User 实体的操作代码。
- `todo.go`：Todo 实体的操作代码。

注意：通常不要直接修改自动生成的文件，应修改 Schema 后重新生成。

### 七、Ent Client 是什么？

Ent Client 是操作数据库的入口。

例如：

```go
client, err := ent.Open(
    "mysql",
    dsn,
)
```

这里创建了一个数据库客户端。

之后可以通过：

```go
client.User
```

访问 User 实体相关的数据库操作。

例如：

```go
client.User.Create()
client.User.Query()
client.User.Update()
client.User.Delete()
```

可以把 Client 理解为数据库操作的总入口。

### 八、Data 层的基本结构

本项目中：

```go
type Data struct {
    db *ent.Client
}
```

其中：
- `Data`：Data 层的数据对象。
- `db`：保存 Ent Client。
- `*ent.Client`：Ent 提供的数据库客户端指针。

为什么不在每个 Repository 中重新连接数据库？

因为多个 Repository 可以共享同一个 Client，减少重复连接和资源浪费。

### 九、上半部分复习重点

- [ ] 理解 Data 层的职责。
- [ ] 理解 ORM 的作用。
- [ ] 知道 Ent 是什么。
- [ ] 理解 Schema 的作用。
- [ ] 理解 Fields 和 Mixin。
- [ ] 知道为什么需要执行代码生成。
- [ ] 理解 Ent Client 的作用。
- [ ] 能够看懂 User Schema。

**核心记忆：Schema 定义数据库结构，Ent 根据 Schema 生成代码，Data 使用生成的代码操作数据库。**

---

## 第五部分（下）　数据库连接与 Repository 实现

### 一、NewData：创建数据库连接

Data 层需要先连接数据库，才能执行 CRUD 操作。

本项目使用 Ent 创建客户端：

```go
func NewData(
    c *conf.Data,
    logger log.Logger,
) (*Data, func(), error) {
    client, err := ent.Open(
        "mysql",
        c.Database.Source,
    )
    if err != nil {
        return nil, nil, err
    }

    cleanup := func() {
        client.Close()
    }

    return &Data{db: client}, cleanup, nil
}
```

理解三个返回值：

- `*Data`：创建好的 Data 对象。
- `func()`：清理资源的函数。
- `error`：创建过程中发生的错误。

为什么需要 cleanup？

数据库连接属于需要释放的资源。程序退出时应该关闭连接，避免资源泄漏。

注意：实际项目还应根据 Ent 版本和配置，确认是否执行 Schema 自动迁移。

### 二、DSN 是什么？

DSN 全称 Data Source Name，可以理解为数据库连接信息。

例如：

```text
user:password@tcp(127.0.0.1:3306)/test?parseTime=True
```

通常包含：
- 数据库用户名。
- 数据库密码。
- 数据库地址。
- 端口。
- 数据库名称。
- 连接参数。

本项目从配置文件读取：

```go
c.Database.Source
```

这样就不需要把数据库连接信息硬编码在 Go 代码里。

### 三、Repository 的具体实现

Biz 定义接口：

```go
type UserRepo interface {
    Create(context.Context, *User) (*User, error)
}
```

Data 实现接口：

```go
type userRepo struct {
    data *Data
}
```

构造函数：

```go
func NewUserRepo(
    data *Data,
) biz.UserRepo {
    return &userRepo{data: data}
}
```

为什么传入 `*Data`？

因为 Data 中保存了 Ent Client：

```go
data.db
```

Repository 就可以通过它操作数据库。

### 四、Create：新增用户

```go
func (r *userRepo) Create(
    ctx context.Context,
    user *biz.User,
) (*biz.User, error) {
    u, err := r.data.db.User.
        Create().
        SetUsername(user.Username).
        SetPassword(user.Password).
        SetNickname(user.Nickname).
        Save(ctx)

    if err != nil {
        return nil, err
    }

    user.ID = u.ID
    return user, nil
}
```

执行流程：

1. `r.data.db.User`：选择 User 实体。
2. `Create()`：创建新增操作。
3. `SetUsername()`：设置用户名。
4. `SetPassword()`：设置密码哈希。
5. `SetNickname()`：设置昵称。
6. `Save(ctx)`：执行数据库写入。

注意：这里的 `user` 是 Biz 模型，`u` 是 Ent 模型。

### 五、FindByUsername：按用户名查询

```go
func (r *userRepo) FindByUsername(
    ctx context.Context,
    username string,
) (*biz.User, error) {
    u, err := r.data.db.User.
        Query().
        Where(user.UsernameEQ(username)).
        Only(ctx)

    if err != nil {
        if ent.IsNotFound(err) {
            return nil, biz.ErrUserNotFound
        }
        return nil, err
    }

    return toBizUser(u), nil
}
```

几个重要方法：

- `Query()`：开始查询。
- `Where()`：添加查询条件。
- `UsernameEQ()`：用户名等于指定值。
- `Only()`：要求查询结果恰好一条。

如果没有找到记录，Ent 会返回 NotFound 错误。

Data 层将它转换成 Biz 定义的 `ErrUserNotFound`。

### 六、FindByID：按 ID 查询

基本思路：

```go
u, err := r.data.db.User.
    Get(ctx, id)
```

这里的 `id` 是 UUID。

如果查询失败：
- 用户不存在：转换为业务层 NotFound 错误。
- 数据库异常：返回原始错误。

不要把所有错误都转换为用户不存在。

### 七、Update：更新用户

Ent 更新操作的基本形式：

```go
u, err := r.data.db.User.
    UpdateOneID(id).
    SetNickname(nickname).
    Save(ctx)
```

含义：

1. 选择 User 实体。
2. 根据 ID 找到用户。
3. 修改昵称。
4. 保存修改。
5. 返回更新后的记录。

更新用户资料时，要明确允许修改哪些字段，不能让用户通过普通资料更新接口随意修改密码或其他敏感字段。

### 八、模型转换 toBiz

为什么需要转换？

因为 Ent 模型和 Biz 模型属于不同层次。

例如：

```go
func toBizUser(u *ent.User) *biz.User {
    return &biz.User{
        ID:       u.ID,
        Username: u.Username,
        Password: u.Password,
        Nickname: u.Nickname,
    }
}
```

这里：
- `*ent.User`：数据库 ORM 模型。
- `*biz.User`：业务领域模型。

转换的好处：
- Biz 不需要依赖 Ent。
- 数据库结构变化时，可以隔离影响。
- 可以控制哪些字段进入业务层。

### 九、ProviderSet 注册

Data 层通常这样注册：

```go
var ProviderSet = wire.NewSet(
    NewData,
    NewTodoRepo,
    NewUserRepo,
)
```

Wire 就知道：
- 如何创建 Data。
- 如何创建 TodoRepo。
- 如何创建 UserRepo。

之后 Biz 的构造函数需要 UserRepo 时，Wire 就能尝试自动组装依赖。

### 十、Data 层常用命令

重新生成 Ent：

```bash
go generate ./internal/data/ent
```

检查项目：

```bash
go build ./...
```

运行项目：

```bash
go run ./cmd/kratos-user
```

### 十一、下半部分复习清单

- [ ] 理解 NewData 的作用。
- [ ] 理解 DSN。
- [ ] 知道 cleanup 为什么存在。
- [ ] 能看懂 Repository 的构造函数。
- [ ] 能看懂 Create 和 Query。
- [ ] 理解 Ent 错误如何转换成 Biz 错误。
- [ ] 理解 UpdateOneID。
- [ ] 理解 toBizUser。
- [ ] 理解 Data ProviderSet。

**核心记忆：Data 层通过 Ent 操作数据库，实现 Biz 层定义的 Repository 接口，并负责模型转换。**

---

## 第六部分（上）　Wire 依赖注入基础

### 一、什么是依赖注入？

依赖注入（Dependency Injection，DI）是一种管理对象之间依赖关系的方式。

例如 UserService 需要 UserUsecase：

```go
type UserService struct {
    uc *biz.UserUsecase
}
```

UserService 依赖 UserUsecase。

最直接的写法：

```go
uc := NewUserUsecase(repo)
service := NewUserService(uc)
```

但项目变大后，需要创建的对象会越来越多，手动组装会很麻烦。

依赖注入就是把这些对象的创建和组装交给专门的工具或代码管理。

### 二、Wire 是什么？

Wire 是 Go 语言的依赖注入代码生成工具。

它可以根据构造函数和 ProviderSet，自动生成对象组装代码。

注意：

- Wire 不是运行时反射容器。
- Wire 在生成代码时分析依赖关系。
- 最终生成的是普通 Go 代码。
- 程序运行时不需要 Wire 持续管理对象。

### 三、构造函数

Wire 主要通过构造函数创建对象。

例如：

```go
func NewUserService(
    uc *biz.UserUsecase,
) *UserService {
    return &UserService{uc: uc}
}
```

这个函数告诉 Wire：

创建 UserService 时，需要先准备一个 UserUsecase。

再看 Biz：

```go
func NewUserUsecase(
    repo UserRepo,
) *UserUsecase {
    return &UserUsecase{repo: repo}
}
```

它告诉 Wire：

创建 UserUsecase 时，需要一个 UserRepo。

Wire 就可以根据这些关系推导创建顺序。

### 四、什么是 Provider？

Provider 可以理解为对象的创建方法。

例如：

```go
NewData
NewUserRepo
NewUserUsecase
NewUserService
```

这些构造函数都可以作为 Provider。

Wire 根据 Provider 的参数和返回值，判断对象之间的依赖关系。

### 五、什么是 ProviderSet？

ProviderSet 是一组 Provider 的集合。

例如 Biz：

```go
var ProviderSet = wire.NewSet(
    NewTodoUsecase,
    NewUserUsecase,
)
```

Data：

```go
var ProviderSet = wire.NewSet(
    NewData,
    NewTodoRepo,
    NewUserRepo,
)
```

Service：

```go
var ProviderSet = wire.NewSet(
    NewTodoService,
    NewUserService,
)
```

这样可以把不同层的构造函数分别管理。

### 六、Wire 如何组装对象？

项目依赖关系：

```text
Data
 ↓
Repository
 ↓
Usecase
 ↓
Service
```

更准确地说：

```text
NewData
   ↓
NewUserRepo
   ↓
NewUserUsecase
   ↓
NewUserService
```

Wire 根据构造函数的参数自动安排创建顺序。

例如 NewUserRepo 需要 Data，Wire 就先创建 Data，再创建 Repository。

### 七、这一部分复习重点

- [ ] 知道依赖注入是什么。
- [ ] 知道 Wire 的作用。
- [ ] 理解构造函数为什么重要。
- [ ] 理解 Provider。
- [ ] 理解 ProviderSet。
- [ ] 能看懂 UserService 到 UserUsecase 的依赖关系。

**核心记忆：Wire 根据构造函数和 ProviderSet，自动生成对象组装代码。**

---

## 第六部分（下）　Wire 生成与项目启动

### 一、wire.go 是什么？

`wire.go` 是 Wire 的注入配置文件。

它告诉 Wire：
- 从哪些 ProviderSet 获取构造函数。
- 最终需要创建什么对象。
- 使用哪个函数作为程序组装入口。

例如：

```go
//go:build wireinject

package main

import (
    "github.com/google/wire"
)

func wireApp(
    *conf.Bootstrap,
    *conf.Server,
    *conf.Data,
) (*kratos.App, func(), error) {
    panic(wire.Build(
        server.ProviderSet,
        data.ProviderSet,
        biz.ProviderSet,
        service.ProviderSet,
        newApp,
    ))
}
```

其中：

```go
wire.Build(...)
```

表示告诉 Wire：根据这些 Provider 组装依赖。

### 二、wire_gen.go 是什么？

`wire_gen.go` 是 Wire 自动生成的代码。

它会根据 wire.go 中的配置，生成实际的对象创建过程。

例如，生成代码可能包含：

```go
dataData, cleanup, err := data.NewData(...)
if err != nil {
    return nil, nil, err
}

userRepo := data.NewUserRepo(dataData)
userUsecase := biz.NewUserUsecase(userRepo)
userService := service.NewUserService(userUsecase)
```

这就是依赖注入的具体实现。

注意：
- `wire.go`：自己维护的注入配置。
- `wire_gen.go`：自动生成的组装代码。
- 不要直接手动修改 `wire_gen.go`。

### 三、为什么要执行 go generate？

当你修改了构造函数或 ProviderSet，依赖关系可能发生变化。

因此需要重新生成：

```bash
go generate ./...
```

它会查找项目中的 `go:generate` 指令并执行相应命令。

如果 Wire 配置正确，就会更新 `wire_gen.go`。

然后检查：

```bash
go build ./...
```

### 四、newApp 是什么？

`newApp` 通常负责创建 Kratos 应用对象。

例如：

```go
func newApp(
    logger log.Logger,
    hs *http.Server,
    gs *grpc.Server,
) *kratos.App {
    return kratos.New(
        kratos.Logger(logger),
        kratos.Server(hs, gs),
    )
}
```

这里：
- `logger`：日志对象。
- `hs`：HTTP 服务。
- `gs`：gRPC 服务。
- `kratos.New`：创建 Kratos 应用。

### 五、main.go 是什么？

`main.go` 是 Go 程序的入口。

一个简化版本：

```go
func main() {
    app, cleanup, err := wireApp(
        bootstrap,
        serverConfig,
        dataConfig,
    )
    if err != nil {
        panic(err)
    }

    defer cleanup()

    if err := app.Run(); err != nil {
        panic(err)
    }
}
```

主要流程：

1. 调用 wireApp。
2. 创建项目需要的对象。
3. 获取清理函数。
4. 运行 Kratos App。
5. 程序退出时执行 cleanup。

### 六、Kratos App 是什么？

App 是整个 Kratos 应用的运行入口。

它负责管理：
- 服务启动。
- 服务停止。
- 生命周期。
- 注册的 HTTP 和 gRPC Server。

可以理解为整个项目的总控制对象。

### 七、HTTP Server 和 gRPC Server

Kratos 项目可以同时启动两种服务。

HTTP：

```go
hs := http.NewServer(
    http.Address(":8000"),
)
```

gRPC：

```go
gs := grpc.NewServer(
    grpc.Address(":9000"),
)
```

它们是两个独立的网络服务监听入口。

HTTP 常用于 REST API，gRPC 常用于服务间 RPC 通信。

### 八、cleanup 为什么重要？

数据库连接、文件句柄等资源需要在程序退出时释放。

例如：

```go
cleanup := func() {
    client.Close()
}
```

`NewData` 返回 cleanup，Wire 将它传递给程序入口。

最后：

```go
defer cleanup()
```

确保程序退出时执行清理。

如果项目有多个资源清理函数，通常需要按正确顺序组合执行。

### 九、常见问题排查

#### 1. 修改构造函数后编译报错

先执行：

```bash
go generate ./...
```

再执行：

```bash
go build ./...
```

#### 2. Wire 找不到 Provider

检查：
- ProviderSet 是否包含构造函数。
- 构造函数参数能否被提供。
- 返回类型是否匹配。
- 是否存在重复绑定。

#### 3. 服务没有启动

检查：
- main.go 是否调用 app.Run。
- HTTP/gRPC Server 是否传给 newApp。
- Server 是否正确配置监听地址。
- 日志中是否出现监听成功信息。

### 十、本部分复习清单

- [ ] 理解 wire.go 的作用。
- [ ] 理解 wire_gen.go 的作用。
- [ ] 知道什么时候执行 go generate。
- [ ] 理解 newApp。
- [ ] 理解 main.go 的启动流程。
- [ ] 知道 Kratos App 的作用。
- [ ] 理解 HTTP 和 gRPC Server。
- [ ] 理解 cleanup 的资源释放作用。

**核心记忆：wire.go 描述依赖关系，wire_gen.go 负责实际组装，main.go 创建并运行整个 Kratos 应用。**

---

## 第七部分（上）　JWT 基础与 Token 生成

### 一、JWT 是什么？

JWT 全称 JSON Web Token，是一种常见的身份凭证格式。

它通常用于：
- 用户登录后获取身份凭证。
- 客户端保存登录状态。
- 服务端识别请求对应的用户。
- 服务间传递身份信息。

简单理解：

用户登录成功后，服务端签发一个 Token，客户端之后携带它访问需要登录的接口。

### 二、JWT 的组成

JWT 通常由三部分组成：

```text
Header.Payload.Signature
```

#### 1. Header

存放 Token 类型和签名算法。

#### 2. Payload

存放声明（Claims），例如：

```json
{
  "user_id": "用户ID",
  "exp": 1800000000
}
```

#### 3. Signature

用于验证 Token 是否被篡改。

注意：JWT 的 Payload 默认只是编码，不是加密。不要在里面保存密码等敏感信息。

### 三、JWT 的工作流程

```text
用户输入用户名和密码
        ↓
服务端验证账号密码
        ↓
生成 JWT Token
        ↓
返回客户端
        ↓
客户端保存 Token
        ↓
请求时携带 Token
        ↓
服务端验证 Token
        ↓
允许访问或拒绝访问
```

登录成功只代表签发了 Token，不代表之后的每个请求都已经完成身份认证。

### 四、Go 中使用 JWT

安装依赖：

```bash
go get github.com/golang-jwt/jwt/v5
```

导入：

```go
import "github.com/golang-jwt/jwt/v5"
```

本项目使用的是 `jwt/v5`。

### 五、Claims 是什么？

Claims 是 JWT Payload 中保存的声明信息。

例如：

```go
claims := jwt.MapClaims{
    "user_id": userID,
    "exp": time.Now().
        Add(24 * time.Hour).
        Unix(),
}
```

其中：
- `user_id`：用户 ID。
- `exp`：过期时间。
- `time.Now()`：当前时间。
- `Add(24*time.Hour)`：增加 24 小时。
- `Unix()`：转换为 Unix 时间戳。

### 六、生成 Token

基本模板：

```go
func generateToken(
    userID string,
) (string, error) {
    claims := jwt.MapClaims{
        "user_id": userID,
        "exp": time.Now().
            Add(24 * time.Hour).
            Unix(),
    }

    token := jwt.NewWithClaims(
        jwt.SigningMethodHS256,
        claims,
    )

    return token.SignedString(
        []byte(secret),
    )
}
```

理解几个关键函数：

- `jwt.NewWithClaims()`：创建 Token。
- `jwt.SigningMethodHS256`：选择签名算法。
- `SignedString()`：使用密钥签名并生成字符串。

最终返回的就是客户端使用的 Token。

### 七、HS256 是什么？

HS256 是一种 HMAC SHA-256 签名算法。

它使用同一个密钥完成签名和验证。

因此：
- 服务端必须妥善保存密钥。
- 不能把密钥发送给客户端。
- 密钥泄露后，攻击者可能伪造 Token。

正式项目中应将密钥放入配置或环境变量，不要硬编码在源码里。

### 八、Token 过期时间

JWT 通常使用 `exp` 表示过期时间。

例如：

```go
"exp": time.Now().
    Add(24 * time.Hour).
    Unix(),
```

表示 Token 在 24 小时后过期。

过期后，服务端验证应拒绝这个 Token，用户需要重新登录或通过其他机制续期。

### 九、本项目中的登录返回

Biz 层验证密码成功后：

```go
token, err := generateToken(
    user.ID.String(),
)
if err != nil {
    return "", err
}

return token, nil
```

Service 层将 Token 返回：

```go
return &v1.LoginReply{
    Token: token,
    Message: "登录成功",
}, nil
```

客户端得到 Token 后，就可以在后续请求中携带它。

### 十、本部分复习清单

- [ ] 知道 JWT 是什么。
- [ ] 理解 Header、Payload、Signature。
- [ ] 理解 Claims。
- [ ] 知道 `user_id` 和 `exp` 的用途。
- [ ] 能看懂 `NewWithClaims`。
- [ ] 能看懂 `SignedString`。
- [ ] 理解 HS256 和签名密钥。
- [ ] 知道 JWT Payload 默认不加密。
- [ ] 理解 Token 生成与 Token 验证的区别。

**核心记忆：登录成功后，服务端通过 JWT 签发身份凭证；客户端保存 Token，之后携带它访问受保护接口。**

---

## 第七部分（下）　JWT 验证与身份认证

### 一、Token 验证是什么？

生成 Token 只是登录流程的一部分。

用户后续访问受保护接口时，服务端还需要验证 Token。

主要检查：
- Token 格式是否正确。
- 签名是否有效。
- 是否已经过期。
- 是否包含合法的用户身份信息。

验证通过后，才能确认请求携带的身份凭证可信。

### 二、客户端如何携带 Token？

通常使用 HTTP 请求头：

```http
Authorization: Bearer <token>
```

其中：
- `Authorization`：身份认证请求头。
- `Bearer`：表示使用 Bearer Token 认证。
- `<token>`：登录成功后获得的 JWT。

例如：

```http
GET /api/v1/users/me
Authorization: Bearer eyJhbGciOi...
```

不要把 Token 放在 URL 查询参数中，以免泄露到日志或其他记录中。

### 三、Go 中验证 JWT

基本模板：

```go
func parseToken(
    tokenString string,
) (*jwt.Token, error) {
    return jwt.Parse(
        tokenString,
        func(token *jwt.Token) (any, error) {
            if token.Method != jwt.SigningMethodHS256 {
                return nil, errors.New(
                    "unexpected signing method",
                )
            }

            return []byte(secret), nil
        },
    )
}
```

这里：
- `jwt.Parse`：解析并验证 Token。
- `tokenString`：客户端传来的 Token。
- 回调函数：提供验证签名所需的密钥。
- `token.Method`：检查签名算法。

必须限制允许的签名算法，不能盲目相信 Token 自己声明的算法。

### 四、检查 Token 是否有效

解析完成后，还要检查：

```go
token, err := parseToken(tokenString)
if err != nil {
    return err
}

if !token.Valid {
    return errors.New("invalid token")
}
```

`token.Valid` 表示 Token 是否通过验证。

使用标准 JWT Claims 时，还应确保过期时间等声明被正确验证。

### 五、如何获取用户 ID？

如果使用 `jwt.MapClaims`：

```go
claims, ok := token.Claims.(jwt.MapClaims)
if !ok {
    return errors.New("invalid claims")
}

userID, ok := claims["user_id"].(string)
if !ok {
    return errors.New("invalid user id")
}
```

这样就能从 Token 中取出用户 ID。

注意：取出的用户 ID 只能作为经过验证的身份信息使用，不能直接代替权限检查。

### 六、什么是中间件？

中间件（Middleware）是请求处理流程中的一层通用逻辑。

例如：

```text
客户端请求
    ↓
身份认证中间件
    ↓
Service 业务处理
    ↓
返回响应
```

中间件适合处理：
- 身份认证。
- 日志记录。
- 请求耗时统计。
- 限流。
- 权限检查。

这样就不需要在每个业务方法中重复写相同的认证代码。

### 七、认证中间件的基本逻辑

```go
func AuthMiddleware(
    ctx context.Context,
    req interface{},
) (interface{}, error) {
    // 1. 获取请求中的 Token
    // 2. 验证 Token
    // 3. 获取 user_id
    // 4. 将用户身份放入 Context
    // 5. 继续执行后续处理
}
```

这是逻辑示意，不是可以直接注册使用的完整 Kratos 中间件代码。

Kratos 中间件通常使用 `middleware.Middleware` 类型，并通过 HTTP 或 gRPC Server 的中间件配置注册。

### 八、Context 的作用

Context 可以在一次请求的调用链中传递请求级信息。

例如：

```go
ctx = context.WithValue(
    ctx,
    userIDKey,
    userID,
)
```

后续业务逻辑可以从 Context 中读取用户 ID。

实际项目中应使用自定义类型作为 key，避免不同包之间发生键冲突。

不要把密码、密钥等敏感信息随意放入 Context。

### 九、认证和授权的区别

这是两个不同概念。

**认证（Authentication）**

回答：你是谁？

例如：
- Token 是否有效？
- 用户 ID 是多少？

**授权（Authorization）**

回答：你能做什么？

例如：
- 普通用户能否删除其他用户？
- 管理员能否管理全部用户？
- 当前用户能否修改这条数据？

认证成功不代表拥有所有操作权限。

### 十、JWT 安全注意事项

1. 使用足够安全的随机密钥。
2. 不要把密钥硬编码在正式项目中。
3. 设置合理的过期时间。
4. 严格检查签名算法。
5. 不要把密码放进 JWT Payload。
6. 使用 HTTPS 传输 Token。
7. 妥善处理 Token 泄露和失效问题。
8. 对敏感操作额外进行权限检查。

### 十一、本部分复习清单

- [ ] 理解 Token 验证。
- [ ] 知道 Authorization Bearer 的格式。
- [ ] 能看懂 `jwt.Parse`。
- [ ] 理解 `token.Valid`。
- [ ] 知道如何获取 user_id。
- [ ] 理解中间件的作用。
- [ ] 理解 Context 如何传递用户身份。
- [ ] 区分认证与授权。
- [ ] 掌握基本 JWT 安全原则。

**核心记忆：JWT 负责携带身份凭证，中间件负责统一认证，授权负责判断用户是否有权执行具体操作。**

---

## 第八部分（上）　项目结构与请求流程

### 一、完整项目结构

本项目 `kratos-user` 的主要结构：

```text
kratos-user/
├── api/
│   ├── todo/
│   └── user/v1/
├── cmd/
│   └── kratos-user/
│       ├── main.go
│       ├── wire.go
│       └── wire_gen.go
├── configs/
│   └── config.yaml
├── internal/
│   ├── biz/
│   ├── conf/
│   ├── data/
│   ├── server/
│   └── service/
├── go.mod
└── go.sum
```

### 二、每个目录负责什么？

| 目录 | 主要职责 |
|---|---|
| api | 定义接口和通信协议 |
| cmd | 程序入口和依赖组装 |
| configs | 项目配置 |
| internal/biz | 业务规则 |
| internal/data | 数据库操作 |
| internal/server | HTTP、gRPC 服务配置 |
| internal/service | 接口处理 |

记忆方法：

- api：规定接口。
- service：接收请求。
- biz：处理业务。
- data：操作数据。
- server：启动服务。
- cmd：启动整个程序。

### 三、一次注册请求的完整流程

假设客户端发送：

```http
POST /api/v1/users/register
Content-Type: application/json
```

请求体：

```json
{
  "username": "tom",
  "nickname": "Tom",
  "password": "123456"
}
```

请求执行过程：

```text
客户端
  ↓
HTTP Server
  ↓
API 路由
  ↓
Service
  ↓
Biz Usecase
  ↓
Repository 接口
  ↓
Data 实现
  ↓
Ent Client
  ↓
MySQL
```

最后，结果沿调用链返回客户端。

### 四、第一步：API 层

Proto 定义请求和响应：

```proto
message RegisterRequest {
  string username = 1;
  string nickname = 2;
  string password = 3;
}

message RegisterReply {
  string user_id = 1;
  string message = 2;
}
```

作用：
- 规定客户端传什么。
- 规定服务端返回什么。
- 通过代码生成得到 Go 类型。

API 层定义通信协议，不应该承担核心业务逻辑。

### 五、第二步：Service 层

Service 接收请求：

```go
func (s *UserService) RegisterUser(
    ctx context.Context,
    req *v1.RegisterRequest,
) (*v1.RegisterReply, error) {
    user := &biz.User{
        Username: req.Username,
        Nickname: req.Nickname,
        Password: req.Password,
    }

    err := s.uc.Register(ctx, user)
    if err != nil {
        return nil, err
    }

    return &v1.RegisterReply{
        UserId: user.ID.String(),
        Message: "注册成功",
    }, nil
}
```

主要工作：
1. 接收 API 请求。
2. 将请求转换成 Biz 模型。
3. 调用 Usecase。
4. 将结果转换成 API 响应。

Service 不直接操作数据库。

### 六、第三步：Biz 层

Biz 执行注册业务：

```go
func (uc *UserUsecase) Register(
    ctx context.Context,
    user *User,
) error {
    // 参数校验
    // 检查用户名是否重复
    // bcrypt 加密密码
    // 调用 Repository 保存
    return nil
}
```

Biz 决定业务应该如何执行。

例如用户名重复时，Biz 返回业务错误，不应该继续创建用户。

### 七、第四步：Data 层

Data 实现 Repository 接口：

```go
func (r *userRepo) Create(
    ctx context.Context,
    user *biz.User,
) (*biz.User, error) {
    // 使用 Ent 创建用户
    // 保存到 MySQL
    return user, nil
}
```

它负责将业务层需要的数据操作转换成具体数据库操作。

### 八、第五步：数据库

Ent 最终执行数据库写入。

```text
Data
 ↓
Ent Client
 ↓
MySQL
 ↓
users 表
```

数据库保存用户信息，包括：
- UUID。
- 用户名。
- 密码哈希。
- 昵称。
- 创建时间。
- 更新时间。

注意：数据库保存的是 bcrypt 哈希，不是用户输入的原始密码。

### 九、为什么要分层？

如果把所有代码都写在一个函数里，会出现：
- 代码难以维护。
- 数据库更换困难。
- 业务逻辑难以测试。
- 接口和业务耦合。
- 功能扩展困难。

分层之后，每层只负责相对明确的任务。

### 十、本部分复习清单

- [ ] 能看懂项目目录。
- [ ] 知道每一层的职责。
- [ ] 能画出注册请求流程。
- [ ] 理解 API 与 Service 的区别。
- [ ] 理解 Service 如何调用 Biz。
- [ ] 理解 Biz 如何调用 Repository。
- [ ] 理解 Data 如何操作 Ent。
- [ ] 知道 MySQL 在整个流程中的位置。

**核心记忆：请求从 API 进入 Service，再由 Biz 处理业务，Data 操作数据库，最后结果逐层返回。**

---

## 第八部分（下）　独立开发与项目实战

### 一、开发新接口的顺序

以后在 Kratos 中开发一个新接口，可以按照以下顺序：

1. 修改 Proto，定义请求和响应。
2. 生成 API 代码。
3. 在 Biz 中定义业务模型和 Repository 接口。
4. 在 Data 中实现 Repository。
5. 在 Service 中编写接口处理方法。
6. 注册 HTTP 或 gRPC 服务。
7. 更新 Wire 依赖。
8. 编译并测试。

记忆：

```text id="p4ql6a"
Proto
  ↓
Biz
  ↓
Data
  ↓
Service
  ↓
Server
  ↓
Wire
  ↓
测试
```

这是一个便于初学者理解的开发顺序，并不是所有项目都必须严格按这个顺序。

### 二、修改不同层时要做什么？

| 修改位置 | 后续操作 |
|---|---|
| Proto | 重新生成 API |
| Ent Schema | 重新生成 Ent |
| 构造函数 | 检查 Wire |
| ProviderSet | 重新生成 Wire |
| 配置文件 | 检查配置加载 |
| Service | 检查路由注册 |

常用命令：

```bash
# 生成 API
buf generate

# 生成 Ent
go generate ./internal/data/ent

# 生成 Wire
go generate ./...

# 编译检查
go build ./...
```

### 三、如何调试项目？

推荐按照请求链路逐层排查。

例如注册失败：

1. 检查请求 URL 是否正确。
2. 检查 JSON 字段名称。
3. 检查 Proto 定义。
4. 检查 Service 是否收到请求。
5. 检查 Biz 是否返回错误。
6. 检查 Data 是否成功写入。
7. 检查数据库记录。

不要一遇到错误就修改多个文件。

最好一次只排查一个层次。

### 四、常见问题

#### 1. 找不到 main module

通常是运行目录不正确。

先进入项目根目录：

```bash
cd /home/Mistyriver/new-study/week8/kratos/kratos-user
```

再运行：

```bash
go run ./cmd/kratos-user
```

#### 2. Wire 参数不匹配

可能是修改了构造函数，却没有重新生成 Wire。

执行：

```bash
go generate ./...
```

#### 3. Ent 找不到字段

可能是修改 Schema 后没有重新生成。

执行：

```bash
go generate ./internal/data/ent
```

#### 4. HTTP 请求 404

检查：
- Proto HTTP 注解。
- HTTP Server 注册代码。
- 请求路径。
- HTTP 服务是否启动。

#### 5. 数据库连接失败

检查：
- MySQL 是否启动。
- DSN 是否正确。
- 用户名和密码。
- 数据库名称。
- 网络和端口。

### 五、HTTP 和 gRPC 的区别

| 对比 | HTTP API | gRPC |
|---|---|---|
| 常见用途 | 前后端通信 | 服务间通信 |
| 数据描述 | 常见为 JSON | Protobuf |
| 传输协议 | 常见 HTTP/1.1 或 HTTP/2 | HTTP/2 |
| 接口定义 | 路由和请求结构 | Proto Service |
| 常见客户端 | 浏览器、Apifox | gRPC Client |

Kratos 可以同时提供 HTTP 和 gRPC 服务。

### 六、项目安全检查

项目完成后，至少检查：

- [ ] 密码使用 bcrypt 哈希。
- [ ] 不返回密码哈希给客户端。
- [ ] JWT 密钥不硬编码在正式环境。
- [ ] Token 有合理的过期时间。
- [ ] 受保护接口验证 Token。
- [ ] 用户只能修改有权限修改的数据。
- [ ] 数据库连接信息放在安全配置中。
- [ ] 对外返回错误时避免泄露内部细节。
- [ ] 对用户输入进行校验。

特别注意：本项目已经实现 JWT 签发，但如果尚未完成验证中间件，就不能认为所有接口已经具备身份认证保护。

### 七、独立开发新模块的模板

例如以后增加一个文章模块：

```text
api/article/v1/
    article.proto

internal/biz/
    article.go

internal/data/
    article.go

internal/data/ent/schema/
    article.go

internal/service/
    article.go
```

开发思路：

1. 定义 Article 模型。
2. 定义 ArticleRepo 接口。
3. 编写 ArticleUsecase。
4. 编写 Article Schema。
5. 生成 Ent。
6. 实现 ArticleRepo。
7. 编写 ArticleService。
8. 注册服务和 Wire ProviderSet。
9. 编译、启动、测试。

### 八、项目核心概念总复习

| 概念 | 作用 |
|---|---|
| Proto | 定义 API 协议 |
| Service | 处理接口请求 |
| Biz | 处理业务逻辑 |
| Usecase | 组织业务流程 |
| Repository | 抽象数据访问 |
| Data | 实现数据访问 |
| Ent | ORM 数据库工具 |
| Schema | 定义数据库结构 |
| Wire | 自动生成依赖组装代码 |
| Middleware | 处理通用请求逻辑 |
| JWT | 身份凭证 |

### 九、项目学习自测

- [ ] 能独立定义一个 Proto 接口。
- [ ] 能解释 Service 和 Biz 的区别。
- [ ] 能定义 Repository 接口。
- [ ] 能实现简单的 Ent CRUD。
- [ ] 能解释 Wire 的依赖注入过程。
- [ ] 能启动 HTTP 和 gRPC 服务。
- [ ] 能使用 Apifox 测试接口。
- [ ] 能解释 JWT 的签发和验证。
- [ ] 能排查常见编译错误。

### 十、下一阶段建议

不要只停留在看懂现有代码。

建议通过增加功能来检验掌握程度：

1. 修改密码。
2. 获取当前登录用户信息。
3. 修改用户昵称。
4. 实现 JWT 认证中间件。
5. 为用户接口增加权限控制。

每个功能都尝试先独立写，再对照项目结构检查。

**最终目标：不是记住 Kratos 的所有 API，而是能够独立完成一个接口从 Proto 到数据库的完整开发流程。**
