package main

import (
	"flag"
	"fmt"
)

func main() {
	// 定义命令行标志
	port := flag.String("port", "8080", "服务器监听端口")
	flag.StringVar(port, "p", "8080", "服务器监听端口（简写）")
	flag.Parse()

	fmt.Println()
	if err := StartServer(*port); err != nil {
		fmt.Printf("服务器启动失败: %v\n", err)
	}
}
