# Linux 基础与开发工具

两个岗位都有 Linux 要求，这是必须打好的基础。

---

## 一、Linux 常用命令

### 1.1 文件操作

```bash
# 目录导航
pwd                     # 当前目录
ls -la                  # 列出所有文件（含隐藏）
cd /path/to/dir         # 切换目录
cd ..                   # 返回上级

# 文件操作
touch file.txt          # 创建空文件
mkdir -p a/b/c          # 递归创建目录
cp src dst              # 复制
mv src dst              # 移动/重命名
rm file.txt             # 删除文件
rm -rf dir/             # 递归删除目录（慎用！）

# 查看文件
cat file.txt            # 查看全部
less file.txt           # 分页查看（/搜索 n下一个 N上一个 q退出）
head -20 file.txt       # 前20行
tail -f app.log         # 实时追踪日志
```

### 1.2 文件权限

```bash
# 权限类型：读(r=4) 写(w=2) 执行(x=1)
# 权限分组：所有者-所属组-其他人

ls -l   # 显示: -rwxr-xr-- 1 user group 1024 May 24 10:00 file.txt

chmod 755 script.sh     # rwxr-xr-x（最常用）
chmod 644 file.txt      # rw-r--r--（文件默认权限）
chmod +x script.sh      # 添加执行权限
chown user:group file   # 修改所有者
```

### 1.3 进程与系统监控

```bash
# 进程
ps aux                  # 查看所有进程
ps aux | grep nginx     # 查找特定进程
top / htop              # 实时监控
kill -9 PID             # 强制终止进程（-9 是最后手段）

# 端口与网络
netstat -tlnp           # 查看监听端口
ss -tlnp                # 推荐替代 netstat
lsof -i :8080           # 查看占用 8080 端口的进程

# 磁盘与内存
df -h                   # 磁盘使用
du -sh dir/             # 目录大小
free -h                 # 内存使用

# 日志查看
tail -f /var/log/app.log
journalctl -u nginx -f  # systemd 服务日志
```

### 1.4 grep + awk + sed 三剑客

```bash
# grep — 文本搜索
grep "ERROR" app.log                          # 搜索含 ERROR 的行
grep -i "error" app.log                       # 忽略大小写
grep -n "ERROR" app.log                       # 显示行号
grep -B 2 -A 2 "ERROR" app.log               # 显示前后2行
grep -v "DEBUG" app.log                       # 排除含 DEBUG 的行

# awk — 文本处理
awk '{print $1, $3}' file.txt                 # 打印第1列和第3列
awk -F ',' '{print $2}' data.csv              # 以逗号分隔，打印第2列
awk '{sum+=$3} END {print sum}' data.txt       # 第3列求和

# sed — 流编辑器
sed 's/old/new/g' file.txt                    # 替换（只输出不修改文件）
sed -i 's/old/new/g' file.txt                 # 替换并修改文件
sed -n '10,20p' file.txt                      # 打印第10到20行
```

### 1.5 Shell 脚本基础

```bash
#!/bin/bash
# 变量
APP_NAME="myapp"
VERSION=1.0

# 条件判断
if [ -d "/var/log/$APP_NAME" ]; then
    echo "目录已存在"
else
    mkdir -p "/var/log/$APP_NAME"
fi

# 循环
for i in {1..5}; do
    echo "序号: $i"
done

# 函数
deploy_app() {
    echo "正在部署 $1..."
    docker-compose up -d
}
deploy_app "myapp"
```

---

## 二、Git 版本控制

### 2.1 基础工作流

```bash
# 配置
git config --global user.name "你的名字"
git config --global user.email "你的邮箱"

# 初始化/克隆
git init
git clone https://github.com/user/repo.git

# 日常流程
git pull                    # 拉取最新
git add .                   # 暂存修改
git commit -m "feat: xxx"   # 提交
git push origin main        # 推送

# 查看状态
git status
git log --oneline --graph
git diff                    # 查看未暂存的修改
git diff --staged           # 查看已暂存的修改
```

### 2.2 分支操作

```bash
# 创建/切换
git branch feature/login
git checkout feature/login
# 或一条命令: git checkout -b feature/login

# 合并
git checkout main
git merge feature/login

# 变基（保持提交历史整洁）
git checkout feature/login
git rebase main

# 删除
git branch -d feature/login       # 本地
git push origin --delete feature/login  # 远程
```

### 2.3 撤销操作

```bash
# 撤销工作区修改（没 add 的）
git checkout -- filename

# 撤销暂存（add 了但没 commit）
git reset HEAD filename

# 撤销最近一次 commit（保留修改）
git reset --soft HEAD~1

# 安全撤销：生成新 commit 来撤销旧 commit
git revert abc1234
```

### 2.4 常用场景

```bash
# 临时切换分支但不想提交
git stash
git checkout other-branch
# ... 做其他事情 ...
git checkout original-branch
git stash pop

# 合并多个 commit 为一个（整理提交历史）
git rebase -i HEAD~3

# cherry-pick：只把一个 commit 应用到当前分支
git cherry-pick abc1234
```

---

## 三、环境搭建实战

### 3.1 开发环境清单
 
```bash
# Go
wget https://go.dev/dl/go1.22.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
export GOPATH=$HOME/go

# Node.js（用 nvm 管理版本）
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.39.0/install.sh | bash
nvm install 18
nvm use 18

# MySQL
# Linux
sudo apt install mysql-server  # Debian/Ubuntu
sudo systemctl start mysql

# Redis
sudo apt install redis-server
redis-cli ping   # 返回 PONG 即正常

# Docker
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER   # 免 sudo 使用
docker run hello-world          # 验证安装
```

### 3.2 部署一个 Go 服务到服务器

```bash
# 1. 交叉编译
GOOS=linux GOARCH=amd64 go build -o app .

# 2. 上传到服务器
scp app user@server:/opt/myapp/

# 3. 创建 systemd 服务
sudo tee /etc/systemd/system/myapp.service << EOF
[Unit]
Description=My Go App
After=network.target

[Service]
Type=simple
User=app
WorkingDirectory=/opt/myapp
ExecStart=/opt/myapp/app
Restart=on-failure

[Install]
WantedBy=multi-user.target
EOF

# 4. 启动
sudo systemctl daemon-reload
sudo systemctl enable myapp
sudo systemctl start myapp
sudo systemctl status myapp

# 5. 查看日志
journalctl -u myapp -f
```

### 3.3 Nginx 反向代理配置

```nginx
server {
    listen 80;
    server_name api.example.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

---

## 四、调试与排错技能

### 4.1 后端调试

```bash
# 查看 Go 进程
ps aux | grep app

# 查看端口占用
lsof -i :8080

# 抓包分析
tcpdump -i any port 8080 -w capture.pcap
# 然后用 Wireshark 打开 capture.pcap 分析

# 测试 API
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"test"}'

# 压力测试（ab 或 wrk）
ab -n 1000 -c 100 http://localhost:8080/api/users
```

### 4.2 前端调试

- Chrome DevTools：Network、Console、Sources、Performance 面板
- React DevTools / Vue DevTools 浏览器插件
- `console.log` / `console.table` / `debugger` 断点

### 4.3 数据库排查

```sql
-- 查看慢查询
SHOW VARIABLES LIKE 'slow_query%';
SHOW VARIABLES LIKE 'long_query_time';

-- 查看正在执行的查询
SHOW PROCESSLIST;

-- 分析查询计划
EXPLAIN SELECT * FROM users WHERE email = 'test@example.com';
-- 关注 type 列：ALL（全表扫描）= 最差，const/eq_ref = 最好
-- 关注 rows 列：扫描行数越少越好
```

---

## 五、面试常见 Linux 问题

| 问题 | 答案要点 |
|------|---------|
| 如何查看文件最后10行？ | `tail -10 file.txt` |
| 如何查找包含 "error" 的日志？ | `grep "error" app.log` |
| 如何查看 8080 端口被谁占用？ | `lsof -i :8080` 或 `ss -tlnp | grep 8080` |
| 如何给脚本添加执行权限？ | `chmod +x script.sh` |
| 如何查看内存使用？ | `free -h` |
| 如何后台运行程序不挂断？ | `nohup ./app &` 或 `screen` / `tmux` |
| 软链接和硬链接的区别？ | 软链接 = 快捷方式（删除原文件则失效），硬链接 = 同一 inode 的别名 |
