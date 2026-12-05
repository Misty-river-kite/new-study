# CSS
[CSS菜鸟教程]([text](https://www.runoob.com/css/css-tutorial.html))
1. 规则：选择器+一条或多条声明
- 选择器：要改变样式的HTML元素
- 声明：由一个属性和一个值组成
2. 声明总以分号`;`结束，以`{}`括起来
```css
p {color:red;text-align:center;}
```
3. 注释

`/* */` 
## id和class选择器
### id选择器
- 为标有特定 id 的 HTML 元素指定特定的样式
- HTML元素以id属性来设置id选择器,CSS 中 id 选择器以 "#" 来定义
```html
<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8"> 
<title>菜鸟教程(runoob.com)</title> 
<style>
#para1
{
	text-align:center;
	color:red;
} 
</style>
</head>

<body>
<p id="para1">Hello World!</p>
<p>这个段落不受该样式的影响。</p>
</body>
</html>
```
### class选择器
- class 选择器有别于id选择器，class可以在多个元素中使用
- class 选择器在 HTML 中以 class 属性表示, 在 CSS 中，类选择器以一个点 . 号显示
- 多个 class 选择器可以使用空格分开
```html
<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8"> 
<title>菜鸟教程(runoob.com)</title> 
<style>
.center {
	text-align:center;
}
.color {
	color:#ff0000;
}
</style>
</head>

<body>
<h1 class="center">标题居中</h1>
<p class="center color">段落居中，颜色为红色。</p> 
</body>
</html>
```
## css创建
### 外部样式表
样式需要应用于很多页面时