# 0. 环境准备（Docker + 连接）

## Docker 安装并启动 Redis

```bash
# 拉取并启动（默认无密码）
docker run -d --name redis -p 6379:6379 redis:7.4

# 进入 redis-cli
docker exec -it redis redis-cli
```

## Go 连接 Redis

```bash
go mod init github.com/my/repo
go get github.com/redis/go-redis/v9
```

```go
package main

import (
    "context"
    "fmt"
    "github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func main() {
    rdb := redis.NewClient(&redis.Options{
        Addr:     "localhost:6379",
        Password: "", // 无密码
        DB:       0,  // 默认库
    })
    defer rdb.Close()

    // 测试连接
    val, err := rdb.Ping(ctx).Result()
    if err != nil {
        panic(err)
    }
    fmt.Println(val) // PONG
}
```



**中文官方文档**

https://redis.uptrace.dev/zh/ 

---

# 1. String（字符串）— 使用频率最高，难度最低

比喻：Redis 的 String 就像便利贴。你可以写一个字（value），贴在任何地方（key），随时撕掉或覆盖。过期时间就是“这张便利贴多久后自动脱落”。

## Redis 命令

命令 参数 解释
SET key value [EX seconds] [PX ms] [NX\|XX] 设置键值。EX 过期秒数，NX 仅不存在时设置，XX 仅存在时设置
GET key 获取值，不存在返回 nil
DEL key [key...] 删除一个或多个 key
EXPIRE key seconds 设置过期时间（秒）
TTL key 查看剩余过期时间，-1 永不过期，-2 已过期/不存在
INCR key 原子加 1（value 必须是整数）
SETNX key value 仅 key 不存在时设置（分布式锁基础）

## go-redis 函数

```go
// 设置（0 表示永不过期）
err := rdb.Set(ctx, "name", "alice", 0).Err()
err := rdb.Set(ctx, "code", "1234", 10*time.Second).Err()

// 获取
val, err := rdb.Get(ctx, "name").Result()
if err == redis.Nil {
    // key 不存在
}

// 仅不存在时设置（分布式锁）
ok, err := rdb.SetNX(ctx, "lock:order:1", "1", 30*time.Second).Result()
// ok == true 表示抢锁成功

// 原子递增
newVal, err := rdb.Incr(ctx, "counter").Result()
```



## 案例：缓存用户信息

```go
func GetUser(ctx context.Context, rdb *redis.Client, userID string) (string, error) {
    key := "user:" + userID
    val, err := rdb.Get(ctx, key).Result()
    if err == redis.Nil {
        // 缓存未命中，查数据库（模拟）
        user := "alice_from_db"
        rdb.Set(ctx, key, user, 5*time.Minute)
        return user, nil
    }
    return val, err
}
```

---

# 2. Hash（哈希）— 使用频率高，难度低

比喻：Hash 就像一张名片。一个 key 代表“某个人”，里面的 field-value 是“姓名”“电话”“邮箱”。不需要把整个名片取出来，就能单独看“电话”。

## Redis 命令

命令 参数 解释
HSET key field value [field value...] 设置一个或多个字段
HGET key field 获取单个字段
HGETALL key 获取所有字段和值
HDEL key field [field...] 删除字段
HMSET key field value... 批量设置（已废弃，用 HSET 替代）
HINCRBY key field increment 字段原子递增

## go-redis 函数

```go
// 批量设置
err := rdb.HSet(ctx, "user:1", "name", "alice", "age", "20").Err()

// 单个获取
name, err := rdb.HGet(ctx, "user:1", "name").Result()

// 获取全部（返回 map）
all, err := rdb.HGetAll(ctx, "user:1").Result()
// all["name"] == "alice"

// 结构体映射（推荐）
type User struct {
    Name string `redis:"name"`
    Age  int    `redis:"age"`
}
var u User
rdb.HGetAll(ctx, "user:1").Scan(&u)
```



## 案例：购物车

```go
// 添加商品（field=商品ID，value=数量）
rdb.HSet(ctx, "cart:user:100", "item:1", 2, "item:2", 1)

// 增加某商品数量
rdb.HIncrBy(ctx, "cart:user:100", "item:1", 1)

// 查看购物车
cart, _ := rdb.HGetAll(ctx, "cart:user:100").Result()
// map[item:1:3 item:2:1]
```

---

# 3. List（列表）— 使用频率高，难度中低

比喻：List 就像一个双端队列（排队买奶茶）。你可以从队头加人（LPUSH），也可以从队尾加人（RPUSH）。从队头取人就是“先来先服务”，从队尾取人就是“后来先服务”（栈）。

## Redis 命令

命令 参数 解释
LPUSH key value [value...] 从左侧（头）插入
RPUSH key value [value...] 从右侧（尾）插入
LPOP key [count] 从左侧弹出
RPOP key [count] 从右侧弹出
LRANGE key start stop 范围查询（0 -1 表示全部）
LLEN key 列表长度
BLPOP key timeout 阻塞式左侧弹出（消息队列）

## go-redis 函数

```go
// 入队
rdb.LPush(ctx, "queue:task", "task1", "task2")
rdb.RPush(ctx, "queue:task", "task3")

// 出队（非阻塞）
val, err := rdb.LPop(ctx, "queue:task").Result()

// 阻塞出队（最多等 5 秒）
vals, err := rdb.BLPop(ctx, 5*time.Second, "queue:task").Result()
// vals[0] = key, vals[1] = value

// 范围查看
items, _ := rdb.LRange(ctx, "queue:task", 0, -1).Result()
```



## 案例：简易任务队列

```go
// 生产者
rdb.RPush(ctx, "tasks", "send_email:1", "send_email:2")

// 消费者（阻塞等待）
for {
    res, err := rdb.BLPop(ctx, 0, "tasks").Result() // 0 = 无限等
    if err != nil {
        break
    }
    task := res[1]
    fmt.Println("处理任务:", task)
}
```

---

# 4. Set（集合）— 使用频率中高，难度中低

比喻：Set 就像一个不允许重复的微信群成员列表。你可以加人、踢人，还可以和另一个群做“共同好友”（交集）、“合并群”（并集）。

Redis 命令

命令 参数 解释
SADD key member [member...] 添加成员
SREM key member [member...] 移除成员
SMEMBERS key 获取所有成员
SISMEMBER key member 判断是否存在
SCARD key 集合大小
SINTER key1 key2 交集（共同好友）
SUNION key1 key2 并集

## go-redis 函数

```go
// 添加
rdb.SAdd(ctx, "tags:article:1", "go", "redis", "docker")

// 判断是否存在
ok, _ := rdb.SIsMember(ctx, "tags:article:1", "go").Result()

// 获取全部
members, _ := rdb.SMembers(ctx, "tags:article:1").Result()

// 交集
common, _ := rdb.SInter(ctx, "user:1:tags", "user:2:tags").Result()
```



## 案例：标签去重 + 共同兴趣

```go
// 给文章打标签（自动去重）
rdb.SAdd(ctx, "article:100:tags", "go", "redis", "go") // 实际只有 2 个

// 找两个用户的共同标签
common, _ := rdb.SInter(ctx, "user:1:tags", "user:2:tags").Result()
```

---

# 5. ZSet（有序集合）— 使用频率中高，难度中，面试高频

比喻：ZSet 就像排行榜。每个成员有一个“分数”（score），Redis 自动按分数排序。你可以查“前 10 名”，也可以查“某人的排名”。

## Redis 命令

命令 参数 解释
ZADD key score member [score member...] 添加成员及分数
ZRANGE key start stop [WITHSCORES] 按排名范围查询（升序）
ZREVRANGE key start stop [WITHSCORES] 按排名范围查询（降序，排行榜常用）
ZSCORE key member 查看成员分数
ZRANK key member 查看升序排名（0 开始）
ZREVRANK key member 查看降序排名
ZINCRBY key increment member 增加成员分数
ZCARD key 成员数量

## go-redis 函数

```go
// 添加/更新分数
rdb.ZAdd(ctx, "rank:game", redis.Z{Score: 100, Member: "alice"})
rdb.ZAdd(ctx, "rank:game", redis.Z{Score: 85, Member: "bob"})

// 排行榜前 10（降序）
top10, _ := rdb.ZRevRangeWithScores(ctx, "rank:game", 0, 9).Result()
// []redis.Z{{Score:100, Member:"alice"}, ...}

// 查看某人排名（降序，从 0 开始）
rank, _ := rdb.ZRevRank(ctx, "rank:game", "alice").Result()

// 加分
rdb.ZIncrBy(ctx, "rank:game", 50, "bob") // bob 变成 135
```



## 案例：实时排行榜

```go
// 用户得分变化
func AddScore(ctx context.Context, rdb *redis.Client, user string, delta float64) {
    rdb.ZIncrBy(ctx, "leaderboard", delta, user)
}

// 获取 Top N
func GetTopN(ctx context.Context, rdb *redis.Client, n int64) []redis.Z {
    res, _ := rdb.ZRevRangeWithScores(ctx, "leaderboard", 0, n-1).Result()
    return res
}
```

---

# 6. 过期与淘汰 — 面试占比高，难度中

比喻：过期策略是“保质期到了自动下架”。淘汰策略是“冰箱满了，先扔哪个”。前者是时间维度，后者是空间维度。

## 过期删除策略（面试常问）

策略 说明 优缺点
惰性删除 访问 key 时才检查是否过期 CPU 友好，内存可能浪费
定期删除 每隔一段时间随机抽查过期 key 折中方案，Redis 实际采用

# 内存淘汰策略（8 种，重点记 4 种）

策略 含义 适用场景
noeviction 不淘汰，写满报错 不允许丢数据
allkeys-lru 所有 key 中淘汰最近最少使用的 最常用，纯缓存
volatile-lru 仅过期 key 中淘汰 LRU 部分 key 需持久
allkeys-lfu 淘汰访问频率最低的 热点数据明显



## go-redis 设置过期

```go
// 方式 1：Set 时带过期
rdb.Set(ctx, "session:abc", "data", 30*time.Minute)

// 方式 2：单独设置
rdb.Expire(ctx, "session:abc", 30*time.Minute)

// 查看剩余时间
ttl, _ := rdb.TTL(ctx, "session:abc").Result()
```

## 面试要点：缓存穿透 / 击穿 / 雪崩

问题 比喻 解决方案
穿透 查一个根本不存在的商品，每次都打到数据库 缓存空值（短 TTL）+ 布隆过滤器
击穿 某个热点 key 突然过期，大量请求打到数据库 互斥锁重建 + 逻辑过期
雪崩 大量 key 同时过期，数据库瞬间被打满 过期时间加随机值 + 多级缓存



---

# 7. Pipeline（管道）— 使用频率中，难度中，面试中频

比喻：Pipeline 就像一次网购下单多件商品，合并成一个包裹发货。原本要往返 10 次（10 个 RTT），现在只往返 1 次。

## 为什么需要 Pipeline

Redis 是请求-响应模式。发一个命令等一个回复，网络往返时间（RTT）可能比命令执行时间还长。Pipeline 把多个命令打包发送，一次性收回复。

注意：Pipeline 不是原子操作，中间可能插入其他客户端的命令 。

## go-redis 案例

```go
pipe := rdb.Pipeline()

// 批量入队命令（不会立即发送）
incr := pipe.Incr(ctx, "pipeline_counter")
pipe.Expire(ctx, "pipeline_counter", time.Hour)
pipe.Set(ctx, "pipeline_key", "value", 0)

// 一次性发送并获取结果
cmds, err := pipe.Exec(ctx)
if err != nil {
    panic(err)
}

fmt.Println(incr.Val()) // 获取 INCR 的结果
```

对比：不用 Pipeline（慢）

```go
// 10 次网络往返
for i := 0; i < 10; i++ {
    rdb.Incr(ctx, "counter")
}
```

---

# 8. 分布式锁 — 面试高频，难度中高

比喻：分布式锁就像公共厕所的门锁。只有拿到钥匙（锁）的人能进去，出来时把钥匙还回去。但钥匙可能过期（自动释放），也可能被人误开（误删）。

## 演进路线（面试常问）

```
SETNX（无过期，死锁）
  → SET key value EX NX（防死锁）
    → Lua 脚本释放（防误删）
      → 看门狗续期（防业务未完成锁过期）
        → Redlock（多节点容错）
```



## 基础实现（go-redis）

```go
// 抢锁：value 用唯一标识（防止误删别人的锁）
lockKey := "lock:order:" + orderID
lockVal := uuid.New().String()

ok, err := rdb.SetNX(ctx, lockKey, lockVal, 10*time.Second).Result()
if !ok {
    return errors.New("获取锁失败")
}
defer func() {
    // 释放锁：必须用 Lua 保证“判断+删除”原子性
    script := `
        if redis.call("GET", KEYS[1]) == ARGV[1] then
            return redis.call("DEL", KEYS[1])
        else
            return 0
        end
    `
    rdb.Eval(ctx, script, []string{lockKey}, lockVal)
}()
```

为什么释放锁要用 Lua？ 如果先 GET 判断是自己的锁，再 DEL，两步之间锁可能过期并被别人抢走，导致误删别人的锁。Lua 脚本在 Redis 中原子执行，避免这个窗口 。

---

# 9. 事务（MULTI/EXEC）— 使用频率低，面试中频

比喻：Redis 事务像“打包价”：你把几个命令放进一个盒子里（MULTI），最后说“结账”（EXEC），Redis 按顺序执行。但没有回滚：如果中间一个命令出错，前面的已经执行了，不会撤销。

## Redis 命令

```bash
MULTI          # 开启事务
SET a 1
INCR a
EXEC           # 执行（返回每个命令的结果）
```

## go-redis 的 TxPipeline

```go
pipe := rdb.TxPipeline() // 事务管道
incr := pipe.Incr(ctx, "tx_counter")
pipe.Expire(ctx, "tx_counter", time.Hour)
_, err := pipe.Exec(ctx)
```

面试要点：Redis 事务不支持回滚。如果命令语法错误（编译期错误），整个事务不执行；如果运行时错误（如对 String 执行 INCR），该命令失败但其他命令继续执行 。

---

# 10. 面试高频问题速查

问题 一句话答案
Redis 为什么快？ 纯内存 + I/O 多路复用 + 单线程无锁
过期删除策略？ 惰性删除 + 定期删除
内存淘汰策略？ 8 种，最常用 allkeys-lru
缓存穿透？ 查不存在的数据 → 缓存空值 + 布隆过滤器
缓存击穿？ 热点 key 过期 → 互斥锁重建
缓存雪崩？ 大量 key 同时过期 → TTL 加随机值
Pipeline 是原子吗？ 不是，只是减少 RTT
Redis 事务能回滚吗？ 不能
分布式锁怎么实现？ SET NX EX + Lua 释放 + 看门狗续期