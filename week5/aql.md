# SQL
- 一种用于管理和操作关系数据库的标准语言
- 数据查询、插入、更新、删除，数据库结构创建和修改
## 一些特点
1. 对大小写不敏感
2. 某些数据库系统要求每条sql语句末端使用分号
3. 分隔每条sql语句的标准方法
## 一些重要指令
1. SELECT/select
- 从数据库中提取数据
2. UPDATE/update
- 更新数据库中的数据
3. DELETE/delete
- 从数据库中删除数据
4. INSERT INTO/insert into
- 向数据库中插入新数据
5. CREATE DATABASE/create datebase
- 创建新数据库
6. ALTER DATEBASE/alter datebase
- 修改数据库
7. CREATE TABLE/create table
- 创建新表
8. ALTER TABLE/alter table
- 变更（改变）数据库表
9. DROR TABLE/dror table
- 删除表
10. CREATE INDEX/create index
- 创建索引（搜索键）
11. DROR INDEX/dror index
- 删除索引

## 一些常用语句
1. SELECT
```SQL
SELECT column_name(s)
FROM table_name
WHERE condition
ORDER BY column_name [ASC|DESC]
```
- column_name(s): 要查询的列
- table_name: 要查询的表
- condition: 查询条件（可选）
- ORDER BY: 排序方式，ASC 表示升序，DESC 表示降序（可选）
2. INSERT INTO
```sql
INSERT INTO table_name (column1, column2, ...)
VALUES (value1, value2, ...)
```
- table_name: 要插入数据的表
- column1, column2, ...: 要插入数据的列
- value1, value2, ...: 对应列的值
3. UPDATE
```sql
UPDATE table_name
SET column1 = value1, column2 = value2, ...
WHERE condition
```
- table_name: 要更新数据的表
- column1 = value1, column2 = value2, ...: 要更新的列及其新值
- condition: 更新条件
4. DELETE
```sql
DELETE FROM table_name
WHERE condition
```
- table_name: 要删除数据的表
- condition: 删除条件
5. CREATE TABLE
```sql
CREATE TABLE table_name (
    column1 data_type constraint,
    column2 data_type constraint,
    ...
)
```
- table_name: 要创建的表名
- column1, column2, ...: 表的列
- data_type: 列的数据类型（如 INT、VARCHAR 等）
- constraint: 列的约束（如 PRIMARY KEY、NOT NULL 等）❓

[更多常用语句]([text](https://www.runoob.com/sql/sql-syntax.html))

## SELECT语句
### SELECT语法
```sql
SELECT column1, column2, ...
FROM table_name;
```
- column1, column2, ...：要选择的字段名称，可以为多个字段。如果不指定字段名称，则会选择所有字段
- table_name：要查询的表名称

特
```sql
SELECT * FROM table_name;
```
- `*`: 通配符，表示选择表中的所有列
## SELECT DISTINCT 语句
-DISTINCT 关键词用于返回唯一不同的值
```sql
SELECT DISTINCT column1, column2, ...
FROM table_name;
```

## WHERE子句
- WHERE 子句用于提取那些满足指定条件的记录
```sql
SELECT column1, column2, ...
FROM table_name
WHERE condition;
```
eg:
```sql
SELECT * FROM Websites WHERE country='CN';
```
//从 "Websites" 表中选取国家为 "CN" 的所有网站
- SQL 使用单引号来环绕文本值（大部分数据库系统也接受双引号）
- 在上个实例中 'CN' 文本字段使用了单引
- 如果是数值字段，请不要使用引号 eg：id = 1
### WHERE子句中的运算符
1. `=`
- 等于
2. `<>`
- 不等于
3. `>`
4. `<`
5. `>=`
6. `<=`
7. `BETWEEN`
- 在某个范围内
8. `LIKE`
- 搜索某种模式
- eg:`Select * from emp where ename like 'M%';`//查询 EMP 表中 Ename 列中有 M 的值，M 为要查询内容中的模糊信息
-  `%` 表示多个字值，_ 下划线表示一个字符
- `M%`: 为能配符，正则表达式，表示的意思为模糊查询信息为 M 开头的
- `%M%` : 表示查询包含M的所有内容
-  `%M_` : 表示查询以M在倒数第二位的所有内容
9. `IN`
- 制定针对某个列的多个可能值
- eg：`Select * from emp where sal in (5000,3000,1500);`
//查询 EMP 表 SAL 列中等于 5000，3000，1500 的值
## AND & OR 运算符
eg：
```sql
SELECT * FROM Websites
WHERE alexa > 15
AND (country='CN' OR country='USA');
```
//"Websites" 表中选取 alexa 排名大于 "15" 且国家为 "CN" 或 "USA" 的所有网站
- 使用()来组合复杂语句

## ORDER BY
- 对结果集按照一个列或者多个列进行排序
- ORDER BY 关键字默认按照升序对记录进行排序，如果要降序，使用DESC关键字
### ORDER BY语法
```sql
SELECT column1, column2, ...
FROM table_name
ORDER BY column1, column2, ... ASC|DESC;
```
## INSERT INTO语句
- INSERT INTO 语句用于向表中插入新记录
1. 无需指定要插入数据的列名，只需提供被插入的值
```sql
INSERT INTO table_name
VALUES (value1,value2,value3,...);
```
2. 需要指定列名及被插入的值
```sql
INSERT INTO table_name (column1,column2,column3,...)
VALUES (value1,value2,value3,...);
```
## UPDATE语句
```sql
UPDATE table_name
SET column1 = value1, column2 = value2, ...
WHERE condition;
```
- column1, column2, ...：要修改的字段名称，可以为多个字段
- value1, value2, ...：要修改的值，可以为多个值
- condition：修改条件，用于指定哪些数据要修改

## DELETE语句
- DELETE 语句用于删除表中的行
```sql
DELETE FROM table_name
WHERE condition;
```
- 可以在不删除表的情况下，删除表中所有的行。这意味着表结构、属性、索引将保持不变
```sql
DELETE FROM table_name;
```
## SELECT TOP,LIMIT,ROWNUM 子句
- 限制返回的结果集中的行数，
- 它通常用于只需要查询前几行数据的情况，尤其在数据集非常大时，可以显著提高查询性能
- 在MySQL中使用LIMIT关键字
```sql
SELECT column1, column2, ...
FROM table_name
LIMIT number;
```
## CREATE TABLE 语句
- 用于创建数据库中的表
- 表由行和列组成，每个表都必须有个表名
```sql
CREATE TABLE table_name
(
column_name1 data_type(size),
column_name2 data_type(size),
column_name3 data_type(size),
....
);
```
- column_name 参数规定表中列的名称
- data_type 参数规定列的数据类型

[数据类型参考手册]([text](https://www.runoob.com/sql/sql-datatypes.html))

- 常见数据类型
1. TINYINT
 - 极小整数
2. SMALLINT
 - 小整数
3. INT
 - 普通整数
4. BIGINT
 - 大整数
5. FLOAT
 - 单精度浮点数
6. DOUBLE
 - 双精度浮点数
7. DECIMAL
 - 精确小数
```sql
height FLOAT
price DECIMAL(10,2)
//表示最多十位数字，其中小数部分占2位
```
8. CHAR(n)
 - 固定长度字符串
9. VARCHAR(n)
 - 可变长度字符串
10. TEXT
 - 较长文本
11. LONGTEXT
 - 更长文本
12. DATE
 -  日期
13. TIME
 - 时间
14. DATETIME
 - 日期和时间
15. TIMESTAMP
 - 时间戳
### 约束
1. PRIMARY KEY
- 主键，唯一标识一条记录
2. AUTO_INCREMENT
- 自动递增
3. NOT NULL
- 不允许为空
4. UNIQUE
- 不允许重复
5. DEFAULT
- 设置默认值
- 约束写在类型后面

## sql的基本结构
```sql
SELECT 字段，聚合函数
FROM 表名
WHERE 条件
GROUP BY 分组字段
HAVING 分组条件
ORDER BY 排序字段
LIMIT 数量
```

## DML--表连接
### INNER JOIN - 内连接
```sql
SELECT 字段
FROM 表1
INNER JSON 表2
ON 表1.关联字段 = 表2.关联字段
```
- INNER JSON ：连接两张表
- ON ：指定连接条件
- **只能返回两张表中ON字段能够匹配上的记录**
- 可以使用AS简化代码
```sql
SELECT 字段
FROM 表1 AS 表1别名
INNER JSON 表2 AS 表2别名
ON 表1.关联字段 = 表2.关联字段
```
### LEFT JOIN - 左连接
```sql
SELECT 字段
FROM 表1
LEFT JOIN 表2
ON 表1.关联字段 = 表2.关联字段
```
//LEFT JOIN会保留`表2`的所有记录，右表用NULL填充
### RIGHT JOIN - 右连接
```sql
SELECT 字段
FROM 表1
RIGHT JOIN 表2
ON 表1.关联字段 = 表2.关联字段
```
//RIGHT JOIN会保留`表2`的所有记录，左表用NULL填充
