# Ipaddress

一个类似 ifconfig.me 的HTTP服务器，用于获取客户端的IP地址和请求信息。

## 功能说明

### ifconfig.me 的工作原理

当客户端访问这个服务器时：

1. 客户端（内网IP: 192.168.x.x）通过路由器发送HTTP请求
2. 路由器通过NAT（网络地址转换）将请求转发到互联网
3. 服务器接收到请求时，**读取的源IP地址就是路由器的公网IP**
4. 服务器从 `http.Request.RemoteAddr` 中提取IP地址并返回

**核心原理**：服务器看到的请求源IP就是客户端路由器的公网IP，而不是内网IP。

**本地访问说明**：如果在本机访问 `localhost:8080`，由于请求没有经过路由器（走的是回环接口），服务器会显示 `127.0.0.1`。

## 使用方法

```bash
# 启动服务器（默认端口8080）
go run .

# 指定端口（完整参数）
go run . --port 3000

# 指定端口（简写）
go run . -p 3000

# 或者编译后运行
go build -o ipaddress
./ipaddress -p 8080

# 查看帮助信息
./ipaddress -h
```

## 部署为 Linux 系统服务

### 编译 Linux 版本

```bash
# 编译 Linux AMD64 版本
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ipaddress
```

### 部署步骤

移动编译产物到目标文件夹并增加执行权限

```bash
# 移动编译产物到目标文件夹
mkdir -p /usr/local/ipaddress
mv ipaddress /usr/local/ipaddress
chmod +x /usr/local/ipaddress/ipaddress
```

在/etc/systemd/system/下新建 ipaddress.service

```service
[Unit]
Description=IP Address Service
After=network.target
Wants=network.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/ipaddress/ipaddress -p 11000
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

重载 systemd 并启动服务

```bash
systemctl daemon-reload
systemctl enable ddns.service --now
```

查看服务状态

```bash
sudo systemctl status ipaddress
```

### 服务管理命令

```bash
# 查看服务状态
sudo systemctl status ipaddress

# 查看实时日志
sudo journalctl -u ipaddress -f

# 重启服务
sudo systemctl restart ipaddress

# 停止服务
sudo systemctl stop ipaddress

# 启动服务
sudo systemctl start ipaddress

# 禁用开机自启
sudo systemctl disable ipaddress
```

## API 端点

服务器提供以下端点：

| 端点     | 功能        | 返回格式 | 示例                               |
|--------|-----------|------|----------------------------------|
| `/`    | 返回客户端IP地址 | 纯文本  | `curl http://localhost:8080`     |
| `/ip`  | 返回客户端IP地址 | 纯文本  | `curl http://localhost:8080/ip`  |
| `/all` | 返回所有信息    | JSON | `curl http://localhost:8080/all` |