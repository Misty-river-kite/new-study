package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

/*
 *用http包写了一个超级简化版本的
 */

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users = make(map[string]User)

func SendJSON(w http.ResponseWriter, statu int, date interface{}) {
	w.Header().Set("Content-Type", "application/json")

	//把状态码放入响应头
	w.WriteHeader(statu)

	//把date转换成JSON传到 w 里面
	json.NewEncoder(w).Encode(date)
}

func getUsercookie(r *http.Request) (User, bool) {
	//在用户发送的请求中寻找有没有名字叫"name"的cookie
	cookie, err := r.Cookie("name")
	if err != nil {
		fmt.Println("用户不存在")
		return User{}, false
	}

	//这里凭证的值是用户名
	user, exist := users[cookie.Value]
	return user, exist
}

func main() {
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/getuser", getuserHandler)
	http.HandleFunc("/update", updateHandler)

	fmt.Println("服务器已启动")
	http.ListenAndServe(":8080", nil)
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		SendJSON(w, 400, map[string]string{"error": "只允许POST方法"})
		return
	}

	var user User

	//获取并解析请求体中的数据，将他们存入user中
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		SendJSON(w, 400, map[string]string{"error": "解析JSON错误"})
		return
	}

	users[user.Name] = user

	SendJSON(w, 200, map[string]string{"msg": "注册成功"})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req User

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		SendJSON(w, 400, map[string]string{"error": "解析JSON错误"})
		return
	}

	//设置cookie
	cookie := &http.Cookie{
		Name:  "name",   //凭证的名字
		Value: req.Name, //凭证的值
		Path:  "/",      //凭证的有效起始范围，/ 表示在所有目录下都有效
	}
	http.SetCookie(w, cookie)

	SendJSON(w, 200, "登陆成功")
}

func getuserHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := getUsercookie(r)
	if !ok {
		SendJSON(w, 400, "用户不存在")
		return
	}

	SendJSON(w, 200, user)
}

func updateHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := getUsercookie(r)
	if !ok {
		SendJSON(w, 400, "用户不存在")
		return
	}

	var req User
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return
	}

	users[user.Name] = req
	SendJSON(w, 200, "修改成功")
}
