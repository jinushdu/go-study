# 自动杀端口 + 编译 + 启动
$port = 8088

# 1. 杀旧进程
$pids = (netstat -ano | Select-String ":$port " | Select-String "LISTENING" | ForEach-Object { ($_ -split '\s+')[-1] } | Sort-Object -Unique)
if ($pids) {
    Write-Host "🔪 正在终止旧进程..." -ForegroundColor Yellow
    foreach ($pid in $pids) {
        taskkill /PID $pid /F 2>$null
        Write-Host "  已终止 PID: $pid" -ForegroundColor Gray
    }
}

# 2. 编译
Write-Host "🔨 编译中..." -ForegroundColor Cyan
go build -o campus-market-ddd.exe ./cmd/server/
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ 编译失败" -ForegroundColor Red
    exit 1
}

# 3. 启动
Write-Host "🚀 启动服务 http://localhost:$port" -ForegroundColor Green
./campus-market-ddd.exe
