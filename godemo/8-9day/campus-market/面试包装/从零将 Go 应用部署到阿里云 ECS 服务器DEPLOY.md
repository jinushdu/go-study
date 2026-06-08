# 🚀 校园二手交易平台 — 部署指南

> 本文档记录了从零将 Go 应用部署到阿里云 ECS 服务器的完整流程，每一步都有解释，方便学习。

---

## 一、部署前准备（已完成）

### 1.1 服务器环境

| 组件 | 安装方式 | 说明 |
|------|---------|------|
| MySQL 8.0 | Docker 容器 | 数据持久化到 `/root/mysql/data` |
| Redis 6.0+ | 宿主机直接安装 | systemd 管理，开机自启 |
| Go 应用 | 编译后上传 | 静态编译，无需 Go 环境 |

### 1.2 安全配置（重要！）

部署前必须完成的安全加固：

```bash
# 1. MySQL 容器只监听本地（禁止外网访问）
docker run -d --name mysql --restart=always \
  -p 127.0.0.1:3307:3306 \          # 关键：127.0.0.1 只绑本地
  -v /root/mysql/data:/var/lib/mysql \
  -e MYSQL_ROOT_PASSWORD=强密码 \
  mysql:8.0

# 2. Redis 只监听本地 + 设密码
# 编辑 /etc/redis/redis.conf：
#   bind 127.0.0.1
#   requirepass 强密码

# 3. 启用防火墙，只开放必要端口
ufw default deny incoming
ufw allow 22/tcp      # SSH
ufw allow 8080/tcp    # 应用
ufw enable

# 4. 阿里云控制台 → ECS → 安全组 → 同样只放 22 + 8080
```

---

## 二、部署流程（核心步骤）

### 步骤 1：本地交叉编译

Go 最大的优势之一是**交叉编译**——在 Windows 上编译出 Linux 可执行文件：

```bash
# 进入项目目录
cd campus-market

# 设置目标平台为 Linux
set GOOS=linux        # Windows CMD
set GOARCH=amd64
set CGO_ENABLED=0     # 静态编译，不依赖 C 库

# 编译
go build -o campus-market main.go

# 验证产物
# 输出应为：ELF 64-bit LSB executable, statically linked
file campus-market
```

> **为什么 CGO_ENABLED=0？** 静态编译的二进制文件不依赖任何 Linux 动态库（如 glibc），可以直接在干净的 Linux 上运行。

### 步骤 2：上传到服务器

用 `scp` 或 `pscp` 上传编译产物和静态文件：

```bash
# 上传二进制（50MB 左右）
scp campus-market root@你的IP:/app/

# 上传配置文件
scp configs/config.yaml root@你的IP:/app/configs/

# 上传静态文件（图片等）
scp -r uploads root@你的IP:/app/

# 在服务器上设置可执行权限
ssh root@你的IP "chmod +x /app/campus-market"
```

### 步骤 3：服务器端配置确认

确保 `/app/configs/config.yaml` 中的连接信息正确：

```yaml
server:
  port: 8080
  mode: release        # 生产环境用 release，关闭 debug 日志

mysql:
  host: 127.0.0.1      # 本地连接
  port: 3307
  username: root
  password: 你的MySQL密码
  database: campus_market

redis:
  host: 127.0.0.1      # 本地连接
  port: 6379
  password: "你的Redis密码"
  db: 0

jwt:
  secret: "随机生成的JWT密钥"
  expire: 24h
```

> **为什么要用 127.0.0.1 而不是/服务器公网 IP？**  
> MySQL 和 Redis 不需要对外服务，绑定 127.0.0.1 可以防止被外部扫描和攻击。

### 步骤 4：启动应用（测试运行）

先在前台测试，确认没问题再后台运行：

```bash
cd /app
./campus-market
# 看到以下日志说明成功：
#   配置加载完成  mode=release
#   数据库和Redis连接成功
#   服务器启动     port=:8080

# 另开一个终端测试
curl http://localhost:8080/api/goods
# 返回：{"code":0,"msg":"success","data":{"list":[],...}}
```

按 `Ctrl+C` 停止测试。

### 步骤 5：配置 systemd 服务（生产运行）

用 systemd 管理应用，实现**开机自启 + 崩溃自动重启**：

```bash
# 创建服务定义文件
vim /etc/systemd/system/campus-market.service
```

```ini
[Unit]
Description=Campus Market API
After=network.target docker.service redis.service
# ↑ 等网络、Docker（MySQL）、Redis 就绪后再启动

[Service]
Type=simple
WorkingDirectory=/app
ExecStart=/app/campus-market
Restart=always           # 崩溃后自动重启
RestartSec=5             # 等 5 秒再重启，避免快速循环

# 日志输出到文件
StandardOutput=append:/app/app.log
StandardError=append:/app/app.log

[Install]
WantedBy=multi-user.target  # 多用户模式启动（即开机自启）
```

启用服务：

```bash
systemctl daemon-reload           # 重新加载服务定义
systemctl enable campus-market    # 设置开机自启
systemctl start campus-market     # 立即启动
systemctl status campus-market    # 查看状态
```

---

## 三、日常运维命令

```bash
# 查看服务状态
systemctl status campus-market

# 停止服务
systemctl stop campus-market

# 启动服务
systemctl start campus-market

# 重启服务（更新代码后）
systemctl restart campus-market

# 查看实时日志
tail -f /app/app.log

# 查看最近 50 行日志
journalctl -u campus-market -n 50 --no-pager

# 测试 API 是否正常
curl http://localhost:8080/api/goods
```

---

## 四、更新部署（代码修改后）

```bash
# 1. 本地重新编译
set GOOS=linux GOARCH=amd64 CGO_ENABLED=0
go build -o campus-market main.go

# 2. 上传新版本
scp campus-market root@你的IP:/app/

# 3. 重启服务
ssh root@你的IP "systemctl restart campus-market"

# 4. 验证
curl http://你的IP:8080/api/goods
```

---

## 五、部署架构总览

```
┌──────────────────────────────────────────────┐
│                  阿里云 ECS                    │
│                                              │
│  ┌──────────────────────────────────────┐   │
│  │           ufw 防火墙                   │   │
│  │   ✅ 22 (SSH)    ✅ 8080 (API)        │   │
│  │   ❌ 其他全部拒绝                      │   │
│  └──────────────┬───────────────────────┘   │
│                 │                            │
│  ┌──────────────▼───────────────────────┐   │
│  │     campus-market (systemd)           │   │
│  │     监听 0.0.0.0:8080                 │   │
│  │     开机自启 + 崩溃自动重启            │   │
│  └──────┬──────────────────┬────────────┘   │
│         │                  │                 │
│  ┌──────▼──────┐   ┌──────▼──────┐         │
│  │   MySQL      │   │   Redis     │         │
│  │ Docker 容器  │   │  宿主机安装  │         │
│  │ 127.0.0.1   │   │ 127.0.0.1   │         │
│  │   :3307      │   │   :6379     │         │
│  └─────────────┘   └─────────────┘         │
│                                              │
│  ⚠️ MySQL 和 Redis 都只绑定本地，外网无法访问  │
└──────────────────────────────────────────────┘
```

---

## 六、关键技术点解释

| 概念 | 解释 |
|------|------|
| **交叉编译** | 在一个平台上编译出另一个平台的可执行文件。Go 原生支持，一条命令搞定 |
| **静态编译** (`CGO_ENABLED=0`) | 编译出的二进制不依赖任何 C 库，丢到任何同架构 Linux 都能跑 |
| **systemd** | Linux 的服务管理器，负责开机自启、进程守护、日志管理 |
| **127.0.0.1 vs 0.0.0.0** | `127.0.0.1` 只有本机能连；`0.0.0.0` 所有人都能连。数据库应该用前者 |
| **ufw** | Ubuntu 的防火墙前端，简单好用 |
| **安全组** | 阿里云在虚拟机外的额外防火墙。安全组 + ufw 双重防护 |

---

## ⚠️ 别忘了！

部署完成后去 **阿里云控制台 → ECS → 安全组**，添加入方向规则：
- 端口：`8080`
- 授权对象：`0.0.0.0/0`

否则外网无法访问！验证：

```
浏览器打开：http://121.40.90.16:8080/swagger/index.html
```

---

> 最后更新：2026-06-07
