package main

import (
	"fmt"
	"time"
	"week7/models"

	"gorm.io/gorm"
	//_ "github.com/go-sql-driver/mysql"
	//前面加个_是匿名导入，只执行包的初始化，不直接使用这个包里导出的任何函数或变量
	//两个mysql包不能同时导入，两个驱动注册的名字都是mysql,混用会冲突
)

func main() {
	//Sql()
	//ValueGorm()
	simpleTable()
}

/*func Sql() {
	//连接数据库，用sql包内的Open函数
	dsh := "root:Misty33093@tcp(127.0.0.1:3306)/study" //用户名:密码@连接协议(地址)(mysql的默认端口是3306)/数据库名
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

	/*res, err := db.Exec("insert into users(username,password,age,email) values('a','123456',18,'aaa@example')")
	//""内写sql指令
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(res)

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
}

type User struct {
	ID       int
	Username string
	Email    string
}

func ValueGorm() {
	//连接数据库
	dsh := "root:Misty33093@tcp(127.0.0.1:3306)/study"
	db, err := gorm.Open(mysql.Open(dsh), &gorm.Config{})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(db)

	//查询数据
	var userList []User
	db.Find(&userList)
	fmt.Println(userList)
}*/

type UserModel struct {
	ID        int    //默认为主键
	Username  string `gorm:"not null;unique"`
	Age       int    `gorm:"default:18"`
	CreatedAt time.Time
}

func migrate() {
	err := DB.AutoMigrate(&UserModel{})
	//AutoMigrate接收结构体的值或指针:查询连接的数据库，如果表不存在，就创建表;表存在，就补充缺失的列、索引、约束等，不会删除
	if err != nil {
		fmt.Println("表结构迁移失败", err)
		return
	}
	fmt.Println("表结构迁移成功")
}

func Insert() {
	//一次插入
	/*DB.Create(&models.UserModel{
		Username: "a",
		Age: 25,
	})
	导入一个数据
	*/
	err := DB.Create(&models.UserModel{
		Username: "a",
		Age:      25,
	}).Error
	//返回错误信息
	if err != nil {
		fmt.Println(err)
	}

	//回填插入
	user := models.UserModel{
		Username: "b",
		Age:      25,
	}
	err = DB.Create(&user).Error
	if err != nil {
		fmt.Println(err)
		return
	}

	//插入多个
	var userList = []models.UserModel{
		{Username: "c"},
		{Username: "d"},
	}
	err = DB.Create(&userList).Error
	//DB.Create后会自动调用钩子函数的方法
	if err != nil {
		fmt.Println(err)
		return
	}
}

func query() {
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

	/*所有的查询都可以返回一个error类型的变量
	 *可以用err接受来判断是否查询成功
	 *err := DB.Take(&user)
	 */
}

// 单表操作
func simpleTable() {
	Connect()
	//调用global文件中的Connect函数用来连接数据库
	//migrate()
	//在连接的数据库中新建/修改一个表，默认表名为user_modles
	//Insert()

	//query()
	//update()
	//Delect()
	//HighQuery()
	//Scan()
	//paper()
	//scope()
}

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

func Update() {
	var user = models.UserModel{ID: 19}
	DB.Model(&user).Update("age", 22)
	fmt.Println(user)
}

func UpdateColum() {
	var user = models.UserModel{ID: 19}
	DB.Model(&user).UpdateColumn("age", 22)
	//用法与update一样，但是不会触发钩子函数
	fmt.Println(user)
}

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

func update() {
	Connect()
	save()
	Update()
	UpdateColum()
	Updates()
}

func Delect() {
	var user = models.UserModel{ID: 19}
	DB.Delete(&user)
	//删除ID为9的
	DB.Delete(&models.UserModel{}, 9)
	//删除主键为9的
	DB.Delete(&models.UserModel{}, "username = ?", "a")
	//删除username字段参数为a的

	//批量删除
	DB.Delete(&models.UserModel{}, []int{4, 5})
	//删除主键为4和5的

	//软删除
	DB.Unscoped().Take(&user, 19)
	//这个可以查询到被软删除的数据
	DB.Unscoped().Delete(&user)
	//物理删除，不是改时间
}

func HighQuery() {
	var user models.UserModel
	//直接传条件
	DB.Where("age > ?", 18).Take(&user)
	fmt.Println(user)
	//传结构体
	DB.Debug().Where(models.UserModel{
		Username: "a",
		Age:      18,
	}).Take(&user)
	fmt.Println(user)
	//必须所有条件都符合才输出;不传空值和零值
	//传map
	DB.Debug().Where(map[string]any{
		"age": 0,
	}).Take(&user)
	fmt.Println(user)
	//map可以查询空值和零值

	//嵌套where条件
	query := DB.Where("age > ? and name = ?", 19, "a")
	DB.Debug().Where(query).Take(&user)
	fmt.Println(user)

	//or查询
	DB.Debug().Where("username = ?", "tom").Or("age = ?", 18).Find(&user)
	fmt.Println(user)

	//not查询
	var userList []models.UserModel
	DB.Debug().Not("age > ?", 18).Find(&userList)
	//把age > 18的排除掉
	fmt.Println(userList)

	//排序
	DB.Order("age desc").Find(&userList)
	//按age降序排序
	DB.Order("age asc").Order("id desc").Find(&userList)
	//按age升序排序，age相同的按id进行降序排序
	fmt.Println(userList)
}

func Scan() {
	var nameList []string
	DB.Model(models.UserModel{}).Select("username").Scan(&nameList)
	fmt.Println(nameList)

	DB.Model(models.UserModel{}).Pluck("username", &nameList)
	fmt.Println(nameList)
	//pluch就是select + scan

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

	//去重
	var usernameList []string
	DB.Model(UserModel{}).Distinct("username").Select("username").Scan(&usernameList)
	fmt.Println(usernameList)
}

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

//Scope查询
func Age18(tx *gorm.DB) *gorm.DB {
	return tx.Where("age >= ?", 18)
}

func scope() {
	var userList []models.UserModel
	DB.Scopes(Age18).Find(&userList)
	fmt.Println(userList)
}