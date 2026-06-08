#!/bin/bash
# ============================================================
# 校园二手交易平台 — 服务器一键环境搭建脚本
# 适用：Ubuntu 22.04 / 24.04 阿里云 ECS
# 用法：chmod +x setup-server.sh && ./setup-server.sh
# ============================================================
set -e

# ========== 配置变量（修改这里）==========
MYSQL_PASSWORD="HJBI8qri9Ri2uhnSPppx"      # MySQL root 密码
REDIS_PASSWORD="11XON517H2KD2MYwiYNT"      # Redis 密码
JWT_SECRET="bcIFUURFvceBKaATNF8uEMmKjOJuIOLmMSHUqTevToY="
APP_PORT=8080

echo "========================================"
echo "  校园二手交易平台 — 服务器环境搭建"
echo "========================================"

# ========== 1. 更新系统 ==========
echo "[1/7] 更新系统包..."
apt update -qq && apt upgrade -y -qq

# ========== 2. 安装 Docker ==========
echo "[2/7] 安装 Docker..."
if ! command -v docker &> /dev/null; then
  apt install -y -qq docker.io
  systemctl enable docker --now
fi

# ========== 3. 安装 Redis ==========
echo "[3/7] 安装 Redis..."
if ! command -v redis-server &> /dev/null; then
  apt install -y -qq redis-server
fi

# 配置 Redis：仅本地 + 设密码
sed -i 's/^bind .*/bind 127.0.0.1/' /etc/redis/redis.conf
grep -q "^requirepass" /etc/redis/redis.conf \
  && sed -i "s/^requirepass.*/requirepass $REDIS_PASSWORD/" /etc/redis/redis.conf \
  || echo "requirepass $REDIS_PASSWORD" >> /etc/redis/redis.conf
systemctl enable redis-server --now
systemctl restart redis-server
echo "  Redis: 127.0.0.1:6379, 密码已设置"

# ========== 4. 启动 MySQL Docker 容器 ==========
echo "[4/7] 启动 MySQL 容器..."
mkdir -p /root/mysql/data

# 如果已有同名容器，先删
docker rm -f mysql 2>/dev/null || true

docker run -d --name mysql --restart=always \
  -p 127.0.0.1:3307:3306 \
  -v /root/mysql/data:/var/lib/mysql \
  -e MYSQL_ROOT_PASSWORD="$MYSQL_PASSWORD" \
  mysql:8.0

echo "  MySQL: 127.0.0.1:3307 (数据目录: /root/mysql/data)"

# ========== 5. 等 MySQL 就绪 + 创建数据库 ==========
echo "[5/7] 等待 MySQL 就绪..."
for i in $(seq 1 30); do
  if docker exec mysql mysql -uroot -p"$MYSQL_PASSWORD" -e "SELECT 1" &>/dev/null; then
    break
  fi
  sleep 2
done

docker exec mysql mysql -uroot -p"$MYSQL_PASSWORD" -e \
  "CREATE DATABASE IF NOT EXISTS campus_market DEFAULT CHARSET utf8mb4;"
echo "  数据库 campus_market 已创建"

# ========== 6. 配置防火墙 ==========
echo "[6/7] 配置防火墙..."
if command -v ufw &> /dev/null; then
  ufw --force reset > /dev/null
  ufw default deny incoming > /dev/null
  ufw default allow outgoing > /dev/null
  ufw allow 22/tcp > /dev/null
  ufw allow $APP_PORT/tcp > /dev/null
  ufw --force enable > /dev/null
  echo "  ufw 已启用：仅开放 22 + $APP_PORT"
fi

# ========== 7. 创建应用目录和配置 ==========
echo "[7/7] 创建应用配置..."
mkdir -p /app/configs /app/uploads

cat > /app/configs/config.yaml << YAML
server:
  port: $APP_PORT
  mode: release

mysql:
  host: 127.0.0.1
  port: 3307
  username: root
  password: $MYSQL_PASSWORD
  database: campus_market

redis:
  host: 127.0.0.1
  port: 6379
  password: "$REDIS_PASSWORD"
  db: 0

jwt:
  secret: "$JWT_SECRET"
  expire: 24h

ratelimit:
  rate: 100
  capacity: 100
YAML

echo "========================================"
echo "  ✅ 环境搭建完成！"
echo "========================================"
echo ""
echo "  组件状态："
echo "  ├─ Docker:   $(docker --version | head -1)"
echo "  ├─ MySQL:    127.0.0.1:3307 (Docker, 自动重启)"
echo "  ├─ Redis:    127.0.0.1:6379 (systemd, 开机自启)"
echo "  └─ 防火墙:   22/tcp + $APP_PORT/tcp"
echo ""
echo "  下一步："
echo "  1. 上传 campus-market 二进制到 /app/"
echo "  2. 上传 uploads/ 目录到 /app/uploads/"
echo "  3. 参考 DEPLOY.md 配置 systemd 服务"
echo "  4. 去阿里云安全组开放 $APP_PORT 端口"
echo ""
echo "  凭据保存位置: /root/.app_credentials"
YAML

# 保存凭据
cat > /root/.app_credentials << CRED
MYSQL_PASSWORD=$MYSQL_PASSWORD
REDIS_PASSWORD=$REDIS_PASSWORD
JWT_SECRET=$JWT_SECRET
CRED
chmod 600 /root/.app_credentials
