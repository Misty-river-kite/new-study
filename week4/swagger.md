# go-swagger
把接口信息整理成标准api文档的工具
## 一些常用注释
- swagger:meta
描述整个API项目
```
swagger:route 请求方法 接口路径 接口分类 接口ID
```
- swagger:route
描述一个API接口
- swagger:parameters
描述接口的请求参数
```
in:query 表示放在URL查询字符串中(?id=10)
in:path 表示放在URL路径参数中(/user/10)
in:body 表示放在请求体中(json)
in:header 表示放在请求头中(token)
required:ture 表示参数必填
json:"a" 表示这个字段对应的参数名称是a
```
- swagger:response
描述接口的响应数据，后面+名字是定义一个响应类型
```
in:body 表示响应数据放在响应体中
Result int 表示返回一个整数
json:"result" 表示JSON中哦的字段名是result
```
## 一些指令
- go bulid ./...
检查go代码能否编译
- swagger generate spec =o ./swagger.json
扫描go项目中的swagger注释，生成标准的swagger 2.0 JSON文档



















