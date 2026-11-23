# web工作方式
##  web访问的基本流程
## URL（统一资源定位符）
shcme://host[:port#]/path/.../[?query-string][#anchor]
- scheme：协议
- host：服务器的IP地址或者域名
- port#：端口，http默认是 80，可以省略，其他必须指明
- path：访问资源的路径
- query- string：传给服务器的参数
- anchor：锚，用于定位页面的某个位置，或者提供前段脚本的状态（会被浏览器吞掉）
## URL
- 将主机名或者域名转换为实际IP地址
## http协议
## http请求包
- request包：
request line（请求行）：请求方法、URL、协议
request header（请求头）
request body（请求体）
- 请求方法
get：获取/查询资源信息
post：更新资源信息
  1. get请求体为空
  2. get提交的数据放在URL之后，以？分割URL和数据，参数之间以&相连。post则是放到http包的body中
  3. get提交是数据大小有限制（URL长度限制），post没有
  4. get存在安全问题
- response包
状态行
## keep- alive？
发生完请求后建立tcl链接，可以保存

# go搭建一个web服务器
```func sayHello(w http.ResponseWriter,r *http.Request){
    r.ParseForm()
    //解析客户端发来的请求参数，默认不解析
    fmt.Println(r.Form)
    //打印解析出来的所有参数
    //map类型
    fmt.Println("path",r.URL.Path)
    fmt.Println("scheme",r.URL.Scheme)
    fmt.Println(r.Form["url_long"])
    //寻找名为 url——long 的参数值
    fmt.Fprintf(w,"hello")
    //这个写入到 w 的是输出到客户端的，即显示在浏览器页面上
}

func main() {
    http.HandleFunc("/",sayHello)
    //设置访问路由
    //第一个参数是路由路径，第二个是处理函数，可以单独做，也可以做成闭包
    err := http.ListenAndServer(":9090",nil)
    //第一个参数是监听端口。第二个是处理器，nil是默认路由器
    if err != nil {
        log.Fatal("err:",err)
        //打印错误信息，然后立刻结束整个程序的运行
    }
} 
```

# go是如何使得web工作
## 几个概念
- request：请求信息
- response：响应
- conn：请求链接？
- handler：处理请求和生成返回信息的处理逻辑
## http包运行机制
1. 创建listen socket，监听指定的端口，等待请求
2. listen socket接受客户端请求，得到client socket（requestst），通过client socket与客户端通信
3. 处理客户端请求。首先读取请求头的方法，然后交给相应的handler处理请求，handler处理完毕准备好数据，通过client socket写给客户端

# go的http
## conn 的 goroutine
使用 goroutine 来处理conn的读写事件，保证请求独立
```
c,err := srv.newConn(rw)
if err != nil {
    continue
}
go c.serve()
```
## ServeMux的定义
## go代码的执行流程
