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

---

# 补充笔记
> 说明：下面只补充原文还没有涉及、但实际开发和面试中常用的内容。  
> 排列顺序：**模型与迁移 → 查询补充 → 新增补充 → 更新/删除补充 → 事务 → 关联关系 → 钩子补充 → Context/日志/连接池 → 易错点与面试总结**。  
> 原则：常用的、面试常考的先学；很少用的（如复杂多态关联、插件、自定义 Dialector 等）暂不展开。

## 一、模型定义与表结构迁移（基础，必须掌握）

### 1. AutoMigrate 自动迁移
- 根据结构体自动创建表、补充缺失的字段/索引/约束。
- **只会新增，不会删除已有字段，也不会修改已有字段类型**。
- 函数：`DB.AutoMigrate(dst ...interface{}) error`
  - 参数 `dst`：结构体指针，可以一次传多个，例如 `&User{}`、`&Order{}`。
  - 返回值：`error`，迁移失败返回错误。
```go
func migrate() {
	err := DB.AutoMigrate(&models.UserModel{})
	if err != nil {
		fmt.Println("迁移失败", err)
		return
	}
	fmt.Println("迁移成功")
}
```

### 2. gorm.Model 内置模型
- GORM 自带的基结构体，包含 `ID`、`CreatedAt`、`UpdatedAt`、`DeletedAt`。
- 可以直接嵌入到自己的结构体中，省去重复定义。
```go
type User struct {
	gorm.Model // 相当于自动拥有 ID、CreatedAt、UpdatedAt、DeletedAt
	Name string
	Age  int
}
```

### 3. 常用 gorm tag（字段标签）
- 常用标签：
  - `primaryKey`：指定主键。
  - `autoIncrement`：自增。
  - `not null`：非空。
  - `default:18`：默认值。
  - `unique`：唯一约束。
  - `uniqueIndex` / `index`：唯一索引 / 普通索引，可命名：`index:idx_name`。
  - `column:username`：指定数据库列名。
  - `type:varchar(100)`：指定字段类型。
  - `size:255`：指定长度。
  - `comment:用户名`：字段注释。
  - `gorm:"-"`：忽略该字段，不映射到数据库。
- 注意：**字段名首字母必须大写**（导出字段），否则 GORM 不会映射它。
```go
type UserModel struct {
	ID       uint   `gorm:"primaryKey;autoIncrement"`
	Username string `gorm:"column:username;type:varchar(50);not null;uniqueIndex"`
	Age      int    `gorm:"default:18;comment:年龄"`
	Ignore   string `gorm:"-"`
}
```

### 4. 表名规则与自定义表名
- 默认表名：结构体名转 snake_case 并变复数，例如 `UserModel` → `user_models`。
- 自定义表名：实现 `TableName() string` 方法。
- 也可以在连接时配置 `NamingStrategy{SingularTable: true}` 使用单数表名。
```go
func (UserModel) TableName() string {
	return "users" // 以后该结构体对应的表名就是 users
}
```

### 5. CreatedAt / UpdatedAt 自动维护
- 字段名是 `CreatedAt`、`UpdatedAt` 且类型为 `time.Time` 时，GORM 会在创建/更新时自动填值。
- 如果用了 `Save` 并且自己改了时间，会以你传入的值为准。
```go
type Article struct {
	ID        uint
	Title     string
	CreatedAt time.Time // 创建时自动写入
	UpdatedAt time.Time // 每次更新自动刷新
}
```

## 二、查询补充（高频）

### 1. 查询单条与错误处理
- `First(&user)`：按主键升序取第一条；`Take(&user)`：不排序取一条；`Last(&user)`：按主键降序取最后一条。
- 单条查询查不到时返回 `gorm.ErrRecordNotFound`；`Find(&list)` 查不到不会报错，返回空切片。
- 返回值：`*gorm.DB`，通过 `.Error` 取错误，通过 `.RowsAffected` 取影响行数。
```go
var user models.UserModel
err := DB.First(&user, 1).Error
if errors.Is(err, gorm.ErrRecordNotFound) {
	fmt.Println("用户不存在")
} else if err != nil {
	fmt.Println("其他错误", err)
}
```

### 2. Select 指定字段 / Omit 排除字段
- `Select(query interface{}, args ...interface{})`：只查指定字段，参数可以是字符串、字符串切片。
- `Omit(columns ...string)`：排除指定字段。
```go
var users []models.UserModel
DB.Select("id", "username").Find(&users) // 只查 id 和 username
DB.Omit("created_at").Find(&users)       // 查询结果不包含 created_at
```

### 3. Count 统计数量
- 函数：`DB.Model(&models.UserModel{}).Where(...).Count(&count)`
  - 参数 `count`：`*int64` 类型，用来接收结果。
```go
var count int64
DB.Model(&models.UserModel{}).Where("age >= ?", 18).Count(&count)
fmt.Println(count)
```

### 4. Group + Having 分组与过滤
- `Group(name string)`：按字段分组。
- `Having(query string, args ...interface{})`：对分组后的结果过滤，类似 SQL 的 HAVING。
```go
type AgeCount struct {
	Age   int
	Count int
}
var list []AgeCount
DB.Model(&models.UserModel{}).
	Select("age, count(*) as count").
	Group("age").
	Having("count(*) > ?", 1).
	Scan(&list)
fmt.Println(list)
```

### 5. 原生 SQL：Raw 与 Exec
- `DB.Raw(sql string, args ...interface{}).Scan(&dest)`：执行原生查询，把结果扫描到 `dest`。
- `DB.Exec(sql string, args ...interface{})`：执行增删改等原生 SQL，返回 `*gorm.DB`。
- 参数用 `?` 占位，**不要用字符串拼接用户输入**，否则有 SQL 注入风险。
```go
// 查询
var users []models.UserModel
DB.Raw("select * from user_models where age > ?", 18).Scan(&users)

// 更新
res := DB.Exec("update user_models set age = ? where username = ?", 20, "a")
fmt.Println(res.RowsAffected, res.Error)
```

### 6. 子查询
- 把一个 `*gorm.DB` 查询作为 `Where` 的参数，用 `(?)` 表示子查询。
```go
var users []models.UserModel
sub := DB.Model(&models.UserModel{}).Select("AVG(age)")
DB.Where("age > (?)", sub).Find(&users)
// 等价于：select * from user_models where age > (select AVG(age) from user_models)
```

### 7. FirstOrInit / FirstOrCreate
- 区别（面试常问）：
  - `FirstOrInit(&user)`：查询，查不到只在内存里初始化，**不写入数据库**。
  - `FirstOrCreate(&user)`：查询，查不到就**创建并写入数据库**。
- `Attrs(...)`：只在记录不存在时附加属性，不参与条件查询。
- `Assign(...)`：无论记录是否存在都赋值，并且参与查询/创建。
```go
var user models.UserModel

// 查不到：只初始化到内存，不写入数据库
DB.Where("username = ?", "tom").
	Attrs(models.UserModel{Age: 18}).
	FirstOrInit(&user)

// 查不到：创建并写入数据库
DB.Where("username = ?", "tom").
	Attrs(models.UserModel{Age: 18}).
	FirstOrCreate(&user)
```

### 8. 行锁（悲观锁，面试常考）
- 使用 `clause.Locking{Strength: "UPDATE"}` 生成 `FOR UPDATE`，必须在事务里使用才有意义。
- 函数：`DB.Clauses(clause.Locking{...})`
```go
import "gorm.io/gorm/clause"

DB.Transaction(func(tx *gorm.DB) error {
	var user models.UserModel
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&user, 1).Error; err != nil {
		return err
	}
	return tx.Model(&user).Update("age", user.Age+1).Error
})
```

### 9. Scope 进阶：带参数与分页复用
- `DB.Scopes(funcs ...func(*gorm.DB) *gorm.DB)`：传入若干作用域函数，依次拼接条件。
```go
func AgeGte(age int) func(*gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		return tx.Where("age >= ?", age)
	}
}

func Paginate(page, size int) func(*gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		return tx.Limit(size).Offset((page - 1) * size)
	}
}

var users []models.UserModel
DB.Scopes(AgeGte(18), Paginate(1, 10)).Find(&users)
```

## 三、新增补充

### 1. Create 的返回值与主键回填
- `DB.Create(&user)` 返回 `*gorm.DB`，常用字段：
  - `.Error`：错误。
  - `.RowsAffected`：影响行数。
  - 传入的 `user.ID` 会被自动回填为数据库生成的主键。
- 批量创建：`DB.Create(&users)`，参数指向切片。
```go
user := models.UserModel{Username: "new-user"}
res := DB.Create(&user)
fmt.Println(res.Error, res.RowsAffected, user.ID)
```

### 2. CreateInBatches 分批创建
- 函数：`DB.CreateInBatches(value interface{}, batchSize int)`
  - `value`：指向切片或结构体的指针。
  - `batchSize`：每批插入多少条，比如 100。
- 适合一次插入大量数据，避免单条 SQL 过大。
```go
var users []models.UserModel
for i := 0; i < 1000; i++ {
	users = append(users, models.UserModel{Username: fmt.Sprintf("user-%d", i)})
}
DB.CreateInBatches(&users, 100) // 每 100 条一批插入
```

### 3. 默认值与零值问题
- 字段带 `default` 标签时，结构体传入零值（如 `0`、`""`）会被忽略，使用数据库默认值。
- 想强制写入零值，可以用 `Select` 指定字段，或使用指针类型字段。
```go
type Product struct {
	ID    uint
	Name  string `gorm:"default:未命名"`
	Price int    `gorm:"default:10"`
}

// Name 为空字符串时，会使用默认值“未命名”
DB.Create(&Product{Name: "", Price: 20})

// 用 Select 强制插入 Name 的零值
DB.Select("Name", "Price").Create(&Product{Name: ""})
```

### 4. 冲突处理 OnConflict（高频）
- 场景：唯一索引冲突时，忽略冲突或更新旧数据。
- 函数：`DB.Clauses(clause.OnConflict{...}).Create(&user)`
  - `Columns`：判断冲突的列。
  - `DoNothing`：冲突时什么也不做。
  - `DoUpdates`：冲突时更新指定列，常用 `clause.AssignmentColumns([]string{...})`。
  - `UpdateAll`：冲突时更新所有列。
```go
import "gorm.io/gorm/clause"

// 冲突就忽略
DB.Clauses(clause.OnConflict{DoNothing: true}).
	Create(&models.UserModel{Username: "a", Age: 18})

// 冲突就更新 age、updated_at
DB.Clauses(clause.OnConflict{
	Columns:   []clause.Column{{Name: "username"}},
	DoUpdates: clause.AssignmentColumns([]string{"age", "updated_at"}),
}).Create(&models.UserModel{Username: "a", Age: 20})
```

## 四、更新补充

### 1. 结构体更新零值：Select / Omit
- `Updates` 传结构体默认忽略零值；用 `Select` 选中字段可以强制更新零值。
- `Omit` 可以排除不想更新的字段。
```go
var user = models.UserModel{ID: 1}

// 只更新 Age，即使是零值也会更新
DB.Model(&user).Select("Age").Updates(models.UserModel{Age: 0})

// 更新除 Username 外的非零字段
DB.Model(&user).Omit("Username").Updates(models.UserModel{Username: "x", Age: 18})
```

### 2. 批量条件更新
- `DB.Model(&models.UserModel{}).Where(...).Update(...)`：按条件更新多条记录。
- 如果既没有主键条件也没有 Where，GORM 会返回 `ErrMissingWhereClause`，防止误更新全表。
- `.RowsAffected` 可以查看实际更新了多少行。
```go
res := DB.Model(&models.UserModel{}).
	Where("age < ?", 18).
	Update("age", 18)
fmt.Println(res.RowsAffected, res.Error)

// 确实要更新全表时可以显式写条件或开启 AllowGlobalUpdate
DB.Model(&models.UserModel{}).Where("1 = 1").Update("age", 18)
```

### 3. UpdateColumns 批量更新
- `UpdateColumns`：可以一次更新多个字段，**不触发更新的 Hook，也不自动更新 `UpdatedAt`**。
- 传 map 可以更新零值；传结构体默认忽略零值。
```go
var user = models.UserModel{ID: 1}
DB.Model(&user).UpdateColumns(map[string]any{
	"age":      0,
	"username": "zero",
})
```

### 4. gorm.Expr 表达式更新
- 函数：`gorm.Expr(expr string, args ...interface{})`
  - `expr`：SQL 表达式，例如 `"age + ?"`。
  - `args`：占位符对应的值。
- 用于在原字段基础上增减、拼接等。
```go
DB.Model(&user).Update("age", gorm.Expr("age + ?", 1))
DB.Model(&user).UpdateColumn("age", gorm.Expr("age - ?", 1))
// UpdateColumn 不会触发 Hook，也不会自动更新 UpdatedAt
```

### 5. Save 的注意点（纠错）
- 原笔记里写“Save 更新非零值”不准确：**Save 会保存全部字段（包括零值）**。
- 有主键时更新整行；没有主键时会变成新增。
- 因此不推荐在只需要更新一两个字段时使用 `Save`，容易把其他字段覆盖成零值。
```go
var user = models.UserModel{ID: 1, Username: "new", Age: 0}
DB.Save(&user) // Age=0 也会被写入数据库
```

## 五、删除补充

### 1. 按条件批量删除
- `DB.Delete(&models.UserModel{}, "条件", 参数...)`
- 或 `DB.Where("条件", 参数...).Delete(&models.UserModel{})`
```go
// 删除 age < 18 的所有用户
DB.Where("age < ?", 18).Delete(&models.UserModel{})

// 删除主键在切片中的用户
DB.Delete(&models.UserModel{}, []int{1, 2, 3})
```

### 2. 软删除补充（纠错）
- 软删除字段必须是 `DeletedAt gorm.DeletedAt`，**字段名和类型都要正确**；原模型里的 `DelectAt` 拼写错误，不会生效。
- 软删除后普通查询自动加 `deleted_at IS NULL`。
- `Unscoped()` 可以绕过软删除过滤：查已删除数据、物理删除、更新已删除数据。
- `gorm.DeletedAt` 有 `Valid`、`Time` 两个字段，用来判断是否已软删除。
```go
type UserModel struct {
	ID        uint
	Username  string
	DeletedAt gorm.DeletedAt `gorm:"index"` // 正确写法
}

// 普通删除：软删除
DB.Delete(&user)

// 查询包含已软删除的数据
DB.Unscoped().Find(&users)

// 物理删除
DB.Unscoped().Delete(&user)

// 恢复软删除：把 deleted_at 置空
DB.Model(&user).Unscoped().Update("deleted_at", nil)
```

### 3. 删除 Hook
- 正确方法名是 `BeforeDelete` / `AfterDelete`，原文件中的 `BeforeDelect` 拼写错误不会被调用。
```go
func (u *UserModel) BeforeDelete(tx *gorm.DB) error {
	fmt.Println("删除前执行")
	return nil
}
```

## 六、事务 Transaction（面试高频）

### 1. 为什么用事务
- 多条 SQL 需要“要么全部成功，要么全部失败”，用事务保证原子性。
- 典型场景：转账、下单扣库存、创建用户并初始化关联数据。
- 事务内所有操作必须使用回调参数 `tx`，**不能继续用全局 `DB`**，否则可能不在同一个事务里，甚至导致连接耗尽/死锁。

### 2. 自动事务 Transaction
- 函数：`DB.Transaction(fc func(tx *gorm.DB) error, opts ...*sql.TxOptions) error`
  - `fc`：事务函数，返回 `nil` 提交，返回非 `nil` 回滚。
  - `opts`：可选的事务选项，如隔离级别、只读。
```go
err := DB.Transaction(func(tx *gorm.DB) error {
	if err := tx.Create(&models.UserModel{Username: "tx-user"}).Error; err != nil {
		return err // 返回错误自动回滚
	}
	if err := tx.Model(&models.UserModel{}).
		Where("username = ?", "tx-user").
		Update("age", 20).Error; err != nil {
		return err
	}
	return nil // 返回 nil 自动提交
})
if err != nil {
	fmt.Println("事务失败", err)
}
```

### 3. 手动事务 Begin / Commit / Rollback
- `tx := DB.Begin()`：开启事务，`tx.Error` 不为空说明开启失败。
- `tx.Commit()`：提交；`tx.Rollback()`：回滚。
```go
tx := DB.Begin()
if tx.Error != nil {
	fmt.Println("开启事务失败", tx.Error)
	return
}
defer tx.Rollback() // 提交后再次 Rollback 是安全的，防止中途 return 忘记回滚

if err := tx.Create(&models.UserModel{Username: "manual"}).Error; err != nil {
	return
}
if err := tx.Commit().Error; err != nil {
	fmt.Println("提交失败", err)
}
```

### 4. 事务选项与嵌套事务
- 指定隔离级别：`opts := &sql.TxOptions{Isolation: sql.LevelSerializable, ReadOnly: false}`
- 嵌套事务：在 `tx.Transaction` 里再调用 `tx.Transaction`，GORM 会自动使用保存点（SavePoint）。
```go
err := DB.Transaction(func(tx *gorm.DB) error {
	if err := tx.Create(&models.UserModel{Username: "a"}).Error; err != nil {
		return err
	}
	// 嵌套事务，内层失败只回滚内层保存点
	return tx.Transaction(func(tx2 *gorm.DB) error {
		return tx2.Create(&models.UserModel{Username: "b"}).Error
	})
})
```

### 5. SkipDefaultTransaction（性能）
- GORM 默认把每次 Create/Update/Delete 包在事务里，单条写入可以关闭以提升性能。
```go
DB, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
	SkipDefaultTransaction: true,
})
```

## 七、关联关系 Associations（面试高频）

### 1. 四种关联关系
- **belongs to（属于）**：外键在子表。例：`Profile` 属于 `User`，`Profile` 里有 `UserID`。
- **has one（一对一）**：外键在对方表。例：`User` 有一个 `Profile`。
- **has many（一对多）**：外键在对方表。例：`User` 有多个 `Order`。
- **many2many（多对多）**：需要中间表。例：`User` 和 `Role` 通过 `user_roles` 关联。
```go
type User struct {
	ID      uint
	Name    string
	Profile Profile      // has one
	Orders  []Order      // has many
	Roles   []Role       `gorm:"many2many:user_roles;"` // 多对多
}

type Profile struct {
	ID     uint
	UserID uint // belongs to User 的外键
	Bio    string
}

type Order struct {
	ID     uint
	UserID uint // belongs to User 的外键
	Amount int
}

type Role struct {
	ID   uint
	Name string
}
```

### 2. 关联字段标签：foreignKey / references
- 默认外键：关联结构体名 + `ID`，例如 `UserID`。
- 自定义外键：`gorm:"foreignKey:AuthorID;references:ID"`
  - `foreignKey`：当前/对方表里的外键字段。
  - `references`：被关联表里的主键或唯一字段。
- 级联操作：`gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
```go
type User struct {
	ID      uint
	Orders  []Order `gorm:"foreignKey:AuthorID;references:ID"`
}

type Order struct {
	ID       uint
	AuthorID uint
	Amount   int
}

// 删除用户时订单外键置空
type A struct {
	ID     uint
	Orders []Order `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
```

### 3. 创建关联数据
- `DB.Create(&user)` 会自动创建关联数据（has one / has many / many2many）。
- 生成关联表需要配合 `AutoMigrate`。
```go
user := User{
	Name:    "tom",
	Profile: Profile{Bio: "hello"},
	Orders:  []Order{{Amount: 10}, {Amount: 20}},
	Roles:   []Role{{Name: "admin"}},
}
DB.Create(&user)
```

### 4. Preload 预加载（最常用，解决 N+1）
- 函数：`Preload(query string, args ...interface{}) *gorm.DB`
  - `query`：关联字段名，支持嵌套如 `"Orders.Items"`。
  - `args`：可以是条件字符串+参数，也可以是一个 `func(db *gorm.DB) *gorm.DB` 回调。
- `Preload` 会执行额外 SQL 查询关联数据，避免循环里逐条查询（N+1 问题）。
```go
var users []User
DB.Preload("Orders").Find(&users)

// 带条件预加载
DB.Preload("Orders", "amount > ?", 5).Find(&users)

// 回调里排序
DB.Preload("Orders", func(db *gorm.DB) *gorm.DB {
	return db.Order("amount desc")
}).Find(&users)

// 嵌套预加载 + 同时预加载多个
DB.Preload("Orders").Preload("Profile").Find(&users)
```

### 5. Joins 联表查询
- `Joins(query string, args ...interface{})`：把关联表 JOIN 进来，可以在一条 SQL 里筛选。
- `Joins("Profile")` 是 GORM 的关联简写；复杂条件可以写完整 SQL。
```go
var users []User
DB.Joins("Profile").Find(&users)

// 用关联表条件过滤
DB.Joins("JOIN orders ON orders.user_id = users.id").
	Where("orders.amount > ?", 5).
	Find(&users)

// 同时 Joins 和 Preload
DB.Joins("Profile").Preload("Orders").Find(&users)
```

### 6. Preload 与 Joins 的区别（面试常考）
- `Preload`：多条 SQL，先查主表再查关联表；能填充嵌套切片，推荐用于展示关联数据，避免 N+1。
- `Joins`：一条 SQL 连接查询；适合按关联表条件筛选、聚合，但扫描到嵌套结构需要额外处理。
- 常见回答：**需要拿到关联数据用 Preload；只需要按关联表过滤或统计用 Joins。**

### 7. Association 关联模式
- 通过 `DB.Model(&user).Association("Orders")` 操作已存在对象的关联数据。
- 常用方法：
  - `Find(&orders)`：查询关联。
  - `Append(&order)`：追加关联。
  - `Replace(&order)`：替换全部关联。
  - `Delete(&order)`：删除关联（不删除原始记录）。
  - `Clear()`：清空关联。
  - `Count()`：统计关联数量。
```go
var user User
DB.First(&user, 1)

var orders []Order
DB.Model(&user).Association("Orders").Find(&orders)

DB.Model(&user).Association("Orders").Append(&Order{Amount: 100})
DB.Model(&user).Association("Orders").Delete(&Order{ID: 2})
DB.Model(&user).Association("Orders").Clear()
count := DB.Model(&user).Association("Orders").Count()
fmt.Println(count)
```

### 8. 关联查询补充
- 预加载被软删除的关联数据，可以在 Preload 回调里加 `Unscoped()`。
- 关闭自动创建外键约束：`DisableForeignKeyConstraintWhenMigrating: true`。
```go
DB.Preload("Orders", func(db *gorm.DB) *gorm.DB {
	return db.Unscoped()
}).Find(&users)

DB, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
	DisableForeignKeyConstraintWhenMigrating: true,
})
```

## 八、钩子函数补充

### 1. 完整钩子列表
- 创建：`BeforeCreate`、`AfterCreate`
- 保存：`BeforeSave`、`AfterSave`（Create 和 Update 都会触发）
- 更新：`BeforeUpdate`、`AfterUpdate`
- 删除：`BeforeDelete`、`AfterDelete`
- 查询：`AfterFind`
- 方法签名统一为 `func (u *User) BeforeCreate(tx *gorm.DB) error`，返回 error 会中断操作并回滚事务。
```go
func (u *UserModel) BeforeSave(tx *gorm.DB) error {
	fmt.Println("保存前")
	return nil
}

func (u *UserModel) AfterCreate(tx *gorm.DB) error {
	fmt.Println("创建完成，ID =", u.ID)
	return nil
}

func (u *UserModel) AfterFind(tx *gorm.DB) error {
	fmt.Println("查询完成")
	return nil
}
```

### 2. 钩子里使用 tx
- 钩子参数 `tx` 是当前操作所在的数据库连接/事务，钩子里继续操作数据库应该用 `tx`，不要用全局 `DB`。
```go
func (u *UserModel) AfterCreate(tx *gorm.DB) error {
	// 创建用户后写一条日志，和创建用户处于同一个事务
	return tx.Create(&LogModel{UserID: u.ID, Action: "create"}).Error
}
```

### 3. 跳过钩子
- 方法：`DB.Session(&gorm.Session{SkipHooks: true}).Create(&user)` 跳过所有钩子。
- `UpdateColumn` / `UpdateColumns` 会跳过更新钩子。
- `Delete` 想跳过钩子也可以用 Session。
```go
DB.Session(&gorm.Session{SkipHooks: true}).Create(&user)
DB.Model(&user).UpdateColumn("age", 18) // 不触发 BeforeUpdate/AfterUpdate
```

## 九、Context、日志、连接池与性能

### 1. WithContext 超时控制（常用）
- `DB.WithContext(ctx)`：返回带上下文的 `*gorm.DB`，用于超时、取消、链路追踪。
```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

var users []models.UserModel
err := DB.WithContext(ctx).Find(&users).Error
if err != nil {
	fmt.Println("查询失败或超时", err)
}
```

### 2. 日志 Logger
- `logger.Default.LogMode(level)`：设置日志级别。
  - `logger.Silent`：不打印。
  - `logger.Error`：只打印错误。
  - `logger.Warn`：慢查询和错误。
  - `logger.Info`：打印所有 SQL。
- 自定义 logger 可配置慢查询阈值、忽略记录不存在错误等。
```go
import "gorm.io/gorm/logger"

DB, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
	Logger: logger.Default.LogMode(logger.Info),
})

// 自定义慢查询阈值
DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
	Logger: logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	),
})
```

### 3. 常用 Config 配置
- `PrepareStmt: true`：缓存预编译语句，减少重复编译，提升性能。
- `DryRun: true`：只生成 SQL 不真正执行，调试时看 SQL 很方便。
- `SkipDefaultTransaction: true`：关闭默认事务（前面事务部分讲过）。
```go
DB, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
	PrepareStmt: true,
	DryRun:      true, // 只生成 SQL，不执行
})
stmt := DB.Find(&models.UserModel{}).Statement
fmt.Println(stmt.SQL.String(), stmt.Vars)
```

### 4. 数据库连接池
- 通过 `DB.DB()` 获取底层 `*sql.DB`，再设置连接池参数。
  - `SetMaxOpenConns(n)`：最大打开连接数。
  - `SetMaxIdleConns(n)`：最大空闲连接数。
  - `SetConnMaxLifetime(d)`：连接最长存活时间。
  - `SetConnMaxIdleTime(d)`：连接最长空闲时间。
```go
sqlDB, err := DB.DB()
if err != nil {
	fmt.Println("获取底层连接失败", err)
	return
}
sqlDB.SetMaxOpenConns(100)
sqlDB.SetMaxIdleConns(10)
sqlDB.SetConnMaxLifetime(time.Hour)
sqlDB.SetConnMaxIdleTime(10 * time.Minute)
```

### 5. Session 复用查询条件
- `DB.Session(&gorm.Session{})` 创建一个新的会话，适合复用同一组查询条件，避免条件互相污染。
```go
base := DB.Where("age > ?", 18).Session(&gorm.Session{})

var users []models.UserModel
base.Find(&users) // 条件：age > 18

var count int64
base.Count(&count) // 仍然是 age > 18，不会被上一次查询影响
```

## 十、易错点与面试高频总结

### 1. 查询方法区别（必背）
| 方法 | 排序 | 查不到时 | 转参数 |
|---|---|---|---|
| `First(&user)` | 主键升序 | 返回 `ErrRecordNotFound` | 单个结构体 |
| `Last(&user)` | 主键降序 | 返回 `ErrRecordNotFound` | 单个结构体 |
| `Take(&user)` | 不排序 | 返回 `ErrRecordNotFound` | 单个结构体 |
| `Find(&list)` | 不排序 | 不报错，返回空切片 | 切片或结构体 |

```go
var user models.UserModel
err := DB.Take(&user).Error
if errors.Is(err, gorm.ErrRecordNotFound) {
	fmt.Println("查不到")
}
```

### 2. 更新方法区别（必背）
| 方法 | 能否更新零值 | 是否触发 Hook | 是否更新 UpdatedAt |
|---|---|---|---|
| `Update` / `Updates`（结构体） | 不能（零值忽略） | 是 | 是 |
| `Updates`（map） | 能 | 是 | 是 |
| `Select(...).Updates(...)` | 能 | 是 | 是 |
| `UpdateColumn` / `UpdateColumns` | 能（map） | 否 | 否 |
| `Save` | 能（全部字段都写） | 是 | 是 |

```go
var user = models.UserModel{ID: 1}
DB.Model(&user).Updates(models.UserModel{Age: 0})          // 不会更新 Age
DB.Model(&user).Updates(map[string]any{"age": 0})          // 会更新 Age
DB.Model(&user).Select("Age").Updates(models.UserModel{Age: 0}) // 会更新 Age
```

### 3. 常见报错与解决
- `ErrRecordNotFound`：单条查询没查到，按业务处理即可，不算异常。
- `ErrMissingWhereClause`：Update/Delete 没有条件，GORM 拒绝全表操作；补 `Where`。
- 时间字段扫描报错：MySQL DSN 需要加 `parseTime=true`，例如 `?charset=utf8&parseTime=true`。
- 字段没写入数据库：检查字段名是否首字母大写、是否有 `gorm:"-"`、是否为零值被默认值忽略。
- `BeforeDelect` / `DelectAt` 拼写错误：正确写法是 `BeforeDelete` / `DeletedAt`。

```go
// 全局更新必须显式给条件（兜底写法）
res := DB.Model(&models.UserModel{}).Where("1 = 1").Update("age", 18)
fmt.Println(res.Error, res.RowsAffected)
```

### 4. 防止 SQL 注入
- 用 `?` 占位符传参，GORM 会自动转义；**不要用 `fmt.Sprintf` 拼用户输入**。
```go
// 正确：占位符
DB.Where("username = ?", name).Find(&users)

// 错误：字符串拼接，可能被 SQL 注入
DB.Where("username = '" + name + "'").Find(&users)
```

### 5. 事务常见错误
- 事务回调里必须用 `tx`，不要用全局 `DB`。
- 回调返回 `nil` 才会提交，返回 error 会回滚。
- 不要在事务里执行耗时操作（如 HTTP 请求），会长时间占用连接。
```go
DB.Transaction(func(tx *gorm.DB) error {
	// 正确：用 tx
	return tx.Create(&models.UserModel{Username: "ok"}).Error
})
```

### 6. GORM 面试简答题
1. **GORM 如何防止 SQL 注入？** 使用 `?` 占位符传参，由驱动转义，不直接拼接字符串。
2. **Preload 和 Joins 区别？** Preload 多条 SQL 预加载关联数据，适合嵌套结构、避免 N+1；Joins 单条 SQL 联表，适合按关联表条件筛选。
3. **为什么更新零值不生效？** 结构体更新默认只更新非零值；用 map、`Select` 指定字段或指针字段解决。
4. **软删除原理？** 结构体包含 `gorm.DeletedAt` 字段，Delete 时写入当前时间；普通查询自动追加 `deleted_at IS NULL`；`Unscoped()` 可查/物理删除。
5. **Save 和 Updates 区别？** Save 保存全部字段且能自动创建，容易覆盖零值；Updates 默认只更新非零值，更安全。
6. **GORM 默认事务是什么？** Create/Update/Delete 默认包在事务里，可通过 `SkipDefaultTransaction: true` 关闭。
7. **AutoMigrate 会删字段吗？** 不会，只新增缺失的表、列、索引和约束，不删除旧字段，也不改字段类型。
8. **关联查询 N+1 问题怎么解决？** 使用 `Preload` 提前批量加载关联数据，或用 `Joins` 一次联表查询。
9. **GORM 的 DB 能并发使用吗？** 根 `*gorm.DB` 可以并发使用，但带条件的链式变量不要跨 goroutine 复用；并发场景应使用独立的链或 `Session`/`WithContext`。
10. **UpdateColumn 和 Update 的区别？** `UpdateColumn` 跳过 Hook、不更新 `UpdatedAt`，适合只想改字段不想触发业务逻辑的场景。

```go
// 面试常问的零值更新一例
var user = models.UserModel{ID: 1}
DB.Model(&user).Updates(models.UserModel{Age: 0}) // 不生效
DB.Model(&user).Updates(map[string]any{"age": 0}) // 生效
```
