package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// 全局变量
// currentCmd: 当前待执行的命令
// cmdMutex: 读写锁，保护 currentCmd 和 lastCmdSet 的并发访问
// lastCmdSet: 记录命令最后设置的时间，用于判断命令是否过期
var (
	currentCmd string
	cmdMutex   sync.RWMutex
	lastCmdSet time.Time
)

func main() {
	// 启动命令过期检查协程（每5秒检查一次，超过15秒未更新的命令将被清空）
	go checkCommandExpiry()

	// 设置HTTP路由处理器
	// /cmd/ - 客户端通过GET请求获取待执行的命令
	// /result/ - 客户端通过POST请求发送命令执行结果
	http.HandleFunc("/cmd/", handleCmd)
	http.HandleFunc("/result/", handleResult)

	// 在后台启动HTTP服务器
	go func() {
		fmt.Println("Server started on http://localhost:3000")
		if err := http.ListenAndServe(":3000", nil); err != nil {
			fmt.Printf("Server error: %v\n", err)
		}
	}()

	// 处理用户在终端的输入
	handleUserInput()
}

// handleCmd 处理客户端获取命令的GET请求
func handleCmd(w http.ResponseWriter, r *http.Request) {
	// 只接受GET方法
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 使用读锁获取当前命令（不清空，允许重复执行）
	cmdMutex.RLock()
	cmd := currentCmd
	cmdMutex.RUnlock()

	// 返回命令内容
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(cmd))
}

// handleResult 处理客户端发送命令执行结果的POST请求
func handleResult(w http.ResponseWriter, r *http.Request) {
	// 只接受POST方法
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 从请求体中读取命令执行结果
	result := new(strings.Builder)
	bufio.NewReader(r.Body).WriteTo(result)

	// 在终端显示命令执行结果
	fmt.Printf("\n=== Command Result ===\n%s\n======================\n", result.String())

	// 重新显示提示符
	fmt.Print("> ")

	w.WriteHeader(http.StatusOK)
}

// handleUserInput 处理用户在终端的输入
func handleUserInput() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Enter commands to send to agent:")
	fmt.Print("> ")

	// 循环读取用户输入
	for scanner.Scan() {
		input := scanner.Text()

		// 跳过空输入
		if strings.TrimSpace(input) == "" {
			fmt.Print("> ")
			continue
		}

		// 设置命令（使用写锁保护）
		// 新命令会覆盖旧命令
		cmdMutex.Lock()
		currentCmd = input
		lastCmdSet = time.Now() // 更新命令设置时间
		cmdMutex.Unlock()

		fmt.Printf("Command queued: %s\n", input)
		fmt.Print("> ")
	}

	// 检查扫描错误
	if err := scanner.Err(); err != nil {
		fmt.Printf("Input error: %v\n", err)
	}
}

// checkCommandExpiry 定期检查命令是否过期
// 每5秒检查一次，如果命令超过15秒未更新则清空
// 这样可以确保用户输入的命令是最新的
func checkCommandExpiry() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		cmdMutex.Lock()
		// 如果命令存在且超过15秒未更新，则清空
		if currentCmd != "" && time.Since(lastCmdSet) > 15*time.Second {
			fmt.Println("[Command expired - cleared]")
			currentCmd = ""
		}
		cmdMutex.Unlock()
	}
}
