# web工作方式
1. web访问的基本流程
2. URL（统一资源定位符）
shcme://host[:port#]/path/.../[?query-string][#anchor]
- scheme：协议
- host：服务器的IP地址或者域名
- port#：端口，http默认是 80，可以省略，其他必须指明
- path：访问资源的路径
- query- string：传给服务器的参数
- anchor：锚，用于定位页面的某个位置，或者提供前段脚本的状态（会被浏览器吞掉）
3. URL
- 将主机名或者域名转换为实际IP地址