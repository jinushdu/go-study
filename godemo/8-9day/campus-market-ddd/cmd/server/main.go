// 程序入口
package main

import (
	"campus-market-ddd/pkg/logger"
	"go.uber.org/zap"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// killPortProcess 杀掉占用指定端口的进程
func killPortProcess(port int) {
	out, err := exec.Command("netstat", "-ano").Output()
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, ":"+strconv.Itoa(port)) && strings.Contains(line, "LISTENING") {
			fields := strings.Fields(line)
			if len(fields) >= 5 {
				pid := fields[len(fields)-1]
				exec.Command("taskkill", "/PID", pid, "/F").Run()
				logger.Info("已终止占用端口的旧进程", zap.String("pid", pid))
			}
		}
	}
}

// ensurePortFree 确保端口可用，被占用就杀
func ensurePortFree(addr string) {
	host, port, _ := net.SplitHostPort(addr)
	if host == "" {
		host = "127.0.0.1"
	}

	for i := 0; i < 30; i++ {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 200*time.Millisecond)
		if err != nil {
			return // 端口空闲
		}
		conn.Close()

		// 端口被占 → 杀进程
		p, _ := strconv.Atoi(port)
		killPortProcess(p)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	// 1. 初始化
	app, err := InitializeApp("configs/config.yaml")
	if err != nil {
		logger.Fatal("应用初始化失败", zap.Error(err))
	}
	defer logger.Sync()

	// 2. 确保端口可用
	addr := app.Config.ServerAddr()
	ensurePortFree(addr)

	// 3. 启动
	logger.Info("服务器启动", zap.String("addr", addr))
	if err := app.Engine.Run(addr); err != nil {
		logger.Fatal("服务器启动失败", zap.Error(err))
	}
}
