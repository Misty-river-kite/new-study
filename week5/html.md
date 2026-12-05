# HTML
## HTML基础
### 标题
```html
<h1>这是一个标题</h1>
<h2>这是一个标题</h2>
<h3>这是一个标题</h3>
```
### 段落
```html
<p>这是一个段落。</p>
<p>这是另外一个段落。</p>
```
### 链接
```html
<a href="url">这是一个链接</a>
```
### 图像
```html
<img src="图片相对地址/url"width="数字" height="数字" />
```
## HTML元素
开始标签到结束标签之间的完整结构
### 元素的嵌套
1. <p> 元素（段落）
2. <body> 元素（主体）
3. <html> 元素（根元素）
```html

  <body>
    <p>这是第一个段落。</p>
  </body>

</html>
```
### 空元素
没有内容的元素
1. `<br>`（换行）
2. `<img>`（图片）
3. `<input>`（输入框）
## HTML属性
1. HTML 元素可以设置属性
2. 属性可以在元素中添加附加信息
3. 属性一般描述于开始标签
4. 属性总是以名称/值对的形式出现，比如：name="value"
5. 一般用双引号，单引号也可以
6. 如果属性值本身就含有双引号，那么必须使用单引号

 [HTML标签参考手册]([text](https://www.runoob.com/tags/html-reference.html))
### 全局属性
1. 全局属性
- 所有HTML元素都可以使用的属性
2. 特定元素的属性
- 某些元素仅适用于特定的HTML元素
3. 布尔属性
- 不需要值的属性，存在代表true,不存在代表false
4. 自定义属性

  `data-*`用于存储自定义数据，通常通过 JavaScript 访问
5. 事件处理属性
- 响应特定事件，如点击、鼠标悬停等

[HTML标准属性参考手册]([text](https://www.runoob.com/tags/ref-standardattributes.html))
## HTML标题
### HTML标题
标题（Heading）是通过 `<h1> - <h6>` 标签进行定义的。
`<h1> `定义最大的标题。 `<h6>` 定义最小的标题。

```html
<h1>这是一个标题。</h1>
<h2>这是一个标题。</h2>
<h3>这是一个标题。</h3>
```

### HTML水平线
<hr> 标签在 HTML 页面中创建水平线

```html
<p>这是一个段落。</p>
<hr>
<p>这是一个段落。</p>
<hr>
<p>这是一个段落。</p>
```
### HTML注释
```html
<!-- 这是一个注释 -->
 ```
## 文本格式化
### HTML文本格式化标签
`<b>`定义粗体文本

`<em>`定义着重文字

`<i>`	定义斜体字

`<small>`定义小号字

...

### HTML"计算机输出"标签
`<code>`定义计算机代码

`<kbd>`定义键盘码❓

`<samp>`定义计算机代码样本

...

### HTML 引文, 引用, 及标签定义
`<addr>`定义缩写

`<address>`定义地址

`<bdo>`	定义文字方向

...

[更多标签]([text](https://www.runoob.com/html/html-formatting.html))