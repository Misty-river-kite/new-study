# PHP
- PHP 脚本可以放在文档中的任何位置
- PHP 脚本以 `<?php` 开始，以 `?>` 结束
```php
<?php
// PHP 代码写在 <?php 和 ?> 中间
echo "Hello, PHP!";
?>
```
- echo 用于输出内容
- 每条语句末尾要加 `;`
## 注释
`//`

`#`

`/* */`

## 变量
```php
<?php
$x=5
echo $x;
?>
```
规则
- 变量以 $ 符号开始，后面跟着变量的名称
```php
<?php
$x=5; // 全局变量

function myTest()
{
    $y=10; // 局部变量
    echo "<p>测试函数内变量:<p>";
    echo "变量 x 为: $x";
    echo "<br>";
    echo "变量 y 为: $y";
} 

myTest();

echo "<p>测试函数外变量:<p>";
echo "变量 x 为: $x";
echo "<br>";
echo "变量 y 为: $y";
?>
```
## global关键字
global 关键字用于函数内访问全局变量
```php
<?php
$x=5;
$y=10;
 
function myTest()
{
    global $x,$y;
    $y=$x+$y;
}
 
myTest();
echo $y; // 输出 15
?>
```
- PHP 将所有全局变量存储在一个名为 $GLOBALS[index] 的数组中。 index 保存变量的名称。这个数组可以在函数内部访问，也可以直接用来更新全局变量
```php
<?php
$x=5;
$y=10;
 
function myTest()
{
    $GLOBALS['y']=$GLOBALS['x']+$GLOBALS['y'];
} 
 
myTest();
echo $y;
?>
```
## static作用域
- 希望某个局部变量不要被删除
```php
<?php
function myTest()
{
    static $x=0;
    echo $x;
    $x++;
    echo PHP_EOL;    // 换行符
}
 
myTest();
myTest();
myTest();
?>
```
## 参数作用域
- 参数是通过调用代码将值传递给函数的局部变量
```php
<?php
function myTest($x)
{
    echo $x;
}
myTest(5);
?>
```
# echo 和 print 语句
- echo - 可以输出一个或多个字符串
- print - 只允许输出一个字符串，返回值总为 1
- echo 输出的速度比 print 快， echo 没有返回值，print有返回值1

# EOF使用说明
1. 必须后接分号，否则编译通不过
2. EOF 可以用任意其它字符代替，只需保证结束标识与开始标识一致
3. 结束标识必须顶格独自占一行(即必须从行首开始，前后不能衔接任何空白和字符)
4. *开始标识可以不带引号或带单双引号，不带引号与带双引号效果一致，解释内嵌的变量和转义符号，带单引号则不解释内嵌的变量和转义符号*
```php
<?php
echo <<<EOF
        <h1>我的第一个标题</h1>
        <p>我的第一个段落。</p>
EOF;
// 结束需要独立一行且前后不能空格
?>
```
# PHP数据类型
- 
并置运算符`.`作字符串拼接
1. 整型
2. 浮点型
3. 布尔型
4. 数组
```php
$cars=carry("volvo","bmw")
```
5. 对象❓
- 使用class关键字声明类对象
- 类是可以包含属性和方法的结构
- 在类中定义数据类型，在实例化的类中使用数据类型

6. NULL值
- NULL 值指明一个变量是否为空值

7. 资源类型

`get_resource_type()`函数返回资源类型

8. 常量
1. define()函数
```php
bool define ( string $name , mixed $value [, bool $case_insensitive = false ] )
```
2. const关键字

`const a=1`

3. 常量数组
```php
define("FRUITS", [
    "Apple",
    "Banana",
    "Orange"
]);

echo FRUITS[0]; // 输出 "Apple"
```

# 类型比较
- 松散比较：==，只比较值，不比较类型
- 严格比较：，===，除了比较值，也比较类型

# PHP字符串变量
1. strlen()
- 返回字符串的长度(字节数)
2. strpos()
- 在字符串内查找一个字符或一段指定的文本
- 如果在字符串中找到匹配，该函数会返回第一个匹配的字符位置。如果未找到匹配，则返回 FALSE

# 运算符
1. `a.b`

并置：链接两个字符串

2. `a.=b`

连接两个字符串

[运算符大全]([text](https://www.runoob.com/php/php-operators.html))

# 数组
- 关联数组：键值对数组
[数组排序]([text](https://www.runoob.com/php/php-arrays-sort.html))

# PHP超级全局变量
系统中自带的变量

**`—SERVER`**
- 一个包含了头信息、路径、脚本位置等信息的数组
- 由web服务器创建

# 函数

# 魔术常量

# PHP 与 MySQL




