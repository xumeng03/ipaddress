package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
)

// IPInfo 存储客户端连接信息
type IPInfo struct {
	IPAddress string `json:"ip_addr"`
	UserAgent string `json:"user_agent"`
	Method    string `json:"method"`
	Port      string `json:"port"`
	Forwarded string `json:"forwarded,omitempty"`
	Encoding  string `json:"encoding,omitempty"`
	Language  string `json:"language,omitempty"`
	Referer   string `json:"referer,omitempty"`
}

// getClientIP 获取客户端真实IP地址
func getClientIP(r *http.Request) string {
	// 1. 首先检查 X-Forwarded-For 头（用于代理/负载均衡）
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		// X-Forwarded-For 可能包含多个IP，第一个是原始客户端IP
		ips := strings.Split(forwarded, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// 2. 检查 X-Real-IP 头
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}

	// 3. 使用 RemoteAddr（这是最直接的方式）
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// getIPInfo 收集客户端所有信息
func getIPInfo(r *http.Request) *IPInfo {
	_, port, _ := net.SplitHostPort(r.RemoteAddr)

	return &IPInfo{
		IPAddress: getClientIP(r),
		UserAgent: r.Header.Get("User-Agent"),
		Method:    r.Method,
		Port:      port,
		Forwarded: r.Header.Get("X-Forwarded-For"),
		Encoding:  r.Header.Get("Accept-Encoding"),
		Language:  r.Header.Get("Accept-Language"),
		Referer:   r.Header.Get("Referer"),
	}
}

// handleRoot 处理根路径，返回纯IP
func handleRoot(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "%s\n", ip)
}

// handleIP 处理 /ip 路径
func handleIP(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "%s\n", ip)
}

// handleAll 处理 /all.json 路径，返回JSON格式
func handleAll(w http.ResponseWriter, r *http.Request) {
	info := getIPInfo(r)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(info)
}

// StartServer 启动HTTP服务器
func StartServer(port string) error {
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/ip", handleIP)
	http.HandleFunc("/all", handleAll)

	addr := ":" + port
	log.Printf("🚀 服务器启动在 http://localhost%s", addr)
	log.Printf("📝 可用的端点：")
	log.Printf("   - /          返回IP地址")
	log.Printf("   - /ip        返回IP地址")
	log.Printf("   - /all       返回所有信息（JSON格式）")
	log.Printf("")

	return http.ListenAndServe(addr, nil)
}
