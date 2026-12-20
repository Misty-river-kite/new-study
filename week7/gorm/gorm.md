# GORM
[官方文档]([text](https://gorm.io/zh_CN/docs/))

## go操作原生sql
1. 导入mysql
```
go mod init + 文件名
go get -u github.com/go-sql-driver/mysql
```
2. 连接
```go
func main() {
	//连接数据库，用sql包内的Open函数
	dsh := "root:Misty33093@tcp(127.0.0.1:8080)/数据库" //用户名:密码@连接协议(地址)/数据库名
	db, err := sql.Open("mysql", dsh)
	if err != nil {
		log.Fatalln(err)
		//打印错误并自动退出
		//无法判断有没有连上
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("数据库连接失败:%s", err)
	}
	//向数据库地址发送一个请求包，如果没有回应，则返回err,回应则返回nil
	//数据库有回应说明可以正常发送请求，说明连接成功

	fmt.Println(db)
}

```
3. 执行sql
- 除查询外，使用Exec函数  
```go
res, err := db.Exec("insert into users(username,password,age,email) values('a','123456',18,'aaa@example')")
	//""内写sql指令
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(res)
```
- 查询使用Query函数
```go
rows, err := db.Query("select id,username from users")
	//""内写sql指令，一般 Query 用于查找
	if err != nil {
		fmt.Println(err)
		return
	}
	for rows.Next() {
		//Next方法用于逐行便利查询结果集
		var id int
		var username string
		err = rows.Scan(&id, &username)
		//用于获取数据库中的同名参数
		fmt.Println(id, username, err)
	}
```

## gorm 
- 用结构体来表示数据库的数据
1. 导入gorm
```go
go mod init + 文件名
go get https://gorm.io/zh_CN/docs/
```

### 单表模型与单表操作
- 在gorm中，使用结构体表示一张表
- 通常情况下，我们会使用Model结尾表示它是表的结构
#### 插入
1. 一次插入
```go
    DB.Create(&models.UserModel{
		//models是该目录下的一个文件夹，UserModel是该文件夹的一个go文件内定义的结构体
		Username: "a",
		Age: 25,
	})
	//导入一个数据

	err := DB.Create(&models.UserModel{
		    Username: "a",
		    Age: 25,
	    }).Error
	//返回错误信息
	if err != nil {
		fmt.Println(err)
	}
```
2. 回填插入
```go
user := models.UserModel{
		Username: "b",
		Age:      25,
	}
	err = DB.Create(&user).Error
	if err != nil {
		fmt.Println(err)
		return
	}
```
3. 添加多个
```go
var userList = []models.UserModel{
		{Username: "c"},
		{Username: "d"},
	}
	err = DB.Create(&userList).Error
	if err != nil {
		fmt.Println(err)
		return
	}
```
4. 插入的钩子函数
```go
func (u *UserModel) BeforeCreate(tx *gorm.DB) error {
	//u.Age = 18
	//可以直接加入数据，避免重复
	fmt.Println("创建钩子函数")
	return nil
}
```
#### 查询
```go
var userList []models.UserModel
	//全部查询
	DB.Find(&userList)
	fmt.Println(userList)
	//条件查询
	DB.Find(&userList, "age >= ?", 25)
	fmt.Println(userList)
	//查询单个列表
	var user models.UserModel
	DB.Take(&user)
	fmt.Println(user)
	//带条件的查询

	//根据主键查询
	DB.Take(&user, 4)
	fmt.Println(user)
	//根据主键查第一个，不改变原表
	DB.Debug().First(&user)
	//Debug打印此次sql操作，不干扰其他命令
	fmt.Println(&user)
	//根据主键查最后一个，不改变原表
	DB.Debug().Last(&user)
	fmt.Println(&user)
	//如果提前规定主键，会变成条件查询
	user.ID = 4
	DB.Take(&user)
	fmt.Println(user)
```
**所有的查询都可以返回一个error类型的变量**
**可以用err接受来判断是否查询成功**
**err := DB.Take(&user)**

#### 更新
1. Save 
- 有主键记录就是更新非零值，否则就是创建
```go
func save() {
	var user models.UserModel
	user.ID = 1
	user.Username = "f"
	//把主键ID为1的Username字段换成 f
	user.CreatedAt = time.Now()
	//更新的话时间要自己添加
	DB.Save(&user)
	fmt.Println(user)
}
```
2. Update
- 可以更新零值，必须要有条件
```go
func Update() {
	var user = models.UserModel{ID: 19}
	DB.Model(&user).Update("age", 22)
	fmt.Println(user)
}
```
3. 更新钩子BeforeUpdate
```go
func (u *UserModel) BeforeUpdate(tx *gorm.DB) error {
	fmt.Println("更新的钩子函数")
	return nil
}
```
4. UpdateColum
- 可以更新零值，不会走更新的Hook
```go
func UpdateColum() {
	var user = models.UserModel{ID: 19}
	DB.Model(&user).UpdateColumn("age", 22)
	//用法与update一样，但是不会触发钩子函数
	fmt.Println(user)
}
```
5. Updates
- 如果是结构体，则更新非零值;map可以更新零值
```go
func Updates() {
	var user = models.UserModel{ID: 19}
	DB.Model(&user).Updates(models.UserModel{
		Username: "aaa",
		Age:      18,
	})
	//结构体不能更新0值
	DB.Model(&user).Updates(map[string]any{
		"age": 0,
	})
	//map可以更新0值
	fmt.Println(user)
}
```
5. Expr方法
- 通常用于获取原字段的数据
```go
DB.Model(&user).Update("age",gorm.Expr("age + 1"))
//获取age + 1
```
- 可以和任意更新方法配合使用
#### 删除
1. 单个删除
```go
var user = models.UserModel{ID: 19}
DB.Delete(&user)
//删除ID为9的
DB.Delete(&models.UserModel{}, 9)
//删除主键为9的
DB.Delete(&models.UserModel{}, "username = ?", "a")
//删除username字段参数为a的
```
2. 批量删除

3. 软删除
- 不会把记录从数据库中删除，而是将记录的 DelectAt 设置为当前时间，而后的一般查询方法无法查询到此记录
- 需要在结构体中加入类型为gorm.DelectAt类型的DelectAt字段
- 加入DelectAt字段后，gorm的Delect操作就是软删除
```go
DB.Unscoped().Take(&user,19)
//这个可以查询到被软删除的数据
DB.Unscoped().Delete(&user)
//物理删除，不是改时间
```
#### 单表高级查询
##### Where查询
1. 直接传条件
```go
DB.Where("age > ?", 18).Take(&user)
fmt.Println(user)
```
2. 传结构体
take、first、last知会查主键
```go
DB.Debug().Where(models.UserModel{
	Username: "a",
	Age: 18,
}).Take(&user)
fmt.Println(user)
//必须所有条件都符合才输出;不传空值和零值
```
3. 传map
```go
DB.Debug().Where(map[string]any{
	"age": 0,
}).Take(&user)
fmt.Println(user)
//map可以查询空值和零值
```
4. 嵌套 where 条件
```go
query := DB.Where("age > ? and name = ?",19,"a")
DB.Debug().Where(query).Take(&user)
fmt.Println(user)
```
##### or查询
```go
DB.Debug().Where("username = ?","tom").Or("age = ?",18).Find(&user)
fmt.Println(user)
```
##### not查询
```go
var userList []models.UserModel
DB.Debug().Not("age > ?",18).Find(&userList)
//把age > 18的排除掉
fmt.Println(userList)
```
##### Order排序
```go
	DB.Order("age desc").Find(&userList)
	//按age降序排序
	DB.Order("age asc").Order("id desc").Find(&userList)
	//按age升序排序，age相同的按id进行降序排序
	fmt.Println(userList)
```
### Scan
- 只需要特定字段
```go
var nameList []string
DB.Model(models.UserModel{}).Select("username").Scan(&nameList)
fmt.Println(nameList)

DB.Model(models.UserModel{}).Pluck("username",&nameList)
fmt.Println(nameList)
//pluch就是select + scan
```
2. 查询
```go
//查询部分字段
	//要加结构体
	type User struct {
	    Name string `gorm:"column:username"`
	    //如果名字和数据表的参数名不一样，要加``内的内容;一样就不用加 
	    Age      int
    }
	var userList []User
	DB.Model(models.UserModel{}).Scan(&userList)
	fmt.Println(userList)

	//分组查询，需要结构体
	type UserCount struct {
		Age int
		Count int
	}
	var lis []UserCount
	DB.Model(models.UserModel{}).Select("age,count(*) as count").Group("age").Scan(&lis)
	//as count,取别名，把结果映射到count上
	//count()是一个聚合函数
	//按age分组
	fmt.Println(lis)
```
3. 去重
```go
//去重
	var usernameList []string
	DB.Model(UserModel{}).Distinct("username").Select("username").Scan(&usernameList)
	fmt.Println(usernameList)
```
### 分页查询
```go
func paper() {
	var userList []models.UserModel
	limit := 2
	page := 1

	DB.Limit(2).Offset((page - 1) * limit).Find(&userList)
	page++
	//offset是偏移量，也就是跳过前面多少条数据
	fmt.Println(userList)
	DB.Limit(2).Offset((page - 1) * limit).Find(&userList)
	fmt.Println(userList)
}
```
### Scope
- 很多时候我们经常使用重复的查询方法，就可以把这些方法抽离出来
```go
func Age18(tx *gorm.DB) *gorm.DB {
	return tx.Where("age >= ?", 18)
}

func scope() {
	var userList []models.UserModel
	DB.Scopes(Age18).Find(&userList)
	fmt.Println(userList)
}
```