package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

//swagger:parameters sumNumbers
type SumParams struct {
	//第一个数字
	//
	//in:query
	//required:ture
	A int `json:"a"`
	//第二个数字
	//
	//in:query
	//required:ture
	B int `json:"b"`
}

//swagger:response sumResponse
type sumResponse struct {
	//in:body
	Body struct {
		Result int `json:"result"`
	}
}

// 计算两个整数的和
//
// Response:
// 200:sumResponse
//
//swagger:route GET /sum math sumNumbers
func sumHandler(w http.ResponseWriter, r *http.Request) {
	//获取URL中的 a 和 b
	a, erra := strconv.Atoi(r.URL.Query().Get("a"))
	b, errb := strconv.Atoi(r.URL.Query().Get("b"))

	if erra != nil || errb != nil {
		http.Error(w, "参数必须是整数", http.StatusBadRequest)
		return
	}

	//计算两个数字的和
	reslut := a + b

	//设置响应格式为JSON
	w.Header().Set("Content-Type", "application/json")

	//返回JSON数据
	json.NewEncoder(w).Encode(map[string]int{
		"result": reslut,
	})
}

func main() {
	//注册接口
	http.HandleFunc("/sum", sumHandler)

	//启动服务器
	http.ListenAndServe(":8080", nil)
}
