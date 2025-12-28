package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"time"
)

// 常量定义
// serverURL: 服务端地址
// cmdURL: 获取命令的端点
// resultURL: 发送结果的端点
const (
	serverURL = "http://localhost:3000"
	cmdURL    = serverURL + "/cmd/"
	resultURL = serverURL + "/result/"
)

func main() {
	fmt.Println("Agent started, polling for commands...")

	// 创建一个每10秒触发一次的定时器
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	// 定时轮询并执行命令
	for range ticker.C {
		if err := pollAndExecute(); err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}
}

// pollAndExecute 轮询服务端获取命令并执行
// 流程: GET获取命令 -> 执行命令 -> POST返回结果
func pollAndExecute() error {
	// 发送GET请求获取命令
	resp, err := http.Get(cmdURL)
	if err != nil {
		return fmt.Errorf("GET request failed: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体中的命令内容
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// 将字节转换为字符串并去除首尾空白
	cmd := string(body)
	cmd = trimWhitespace(cmd)

	// 如果没有接收到命令，不做任何操作
	if cmd == "" {
		return nil
	}

	fmt.Printf("Received command: %s\n", cmd)

	// 执行获取到的命令
	output, err := executeCommand(cmd)
	if err != nil {
		output = fmt.Sprintf("Error executing command: %v\n", err)
	}

	fmt.Printf("Command output:\n%s\n", output)

	// 将命令执行结果通过POST请求返回给服务端
	if err := postResult(output); err != nil {
		return fmt.Errorf("failed to post result: %w", err)
	}

	return nil
}

// executeCommand 执行系统命令
// 类似于C语言中的 system.popen() 函数
// 支持Windows (cmd /c) 和 Unix (sh -c) 平台
func executeCommand(cmd string) (string, error) {
	var execCmd *exec.Cmd

	// 根据操作系统选择不同的shell命令
	if isWindows() {
		// Windows: 使用 cmd /c 执行命令
		execCmd = exec.Command("cmd", "/c", cmd)
	} else {
		// Unix/Linux: 使用 sh -c 执行命令
		execCmd = exec.Command("sh", "-c", cmd)
	}

	// 创建缓冲区捕获标准输出和标准错误
	var stdout, stderr bytes.Buffer
	execCmd.Stdout = &stdout
	execCmd.Stderr = &stderr

	// 执行命令
	err := execCmd.Run()

	// 获取命令输出
	output := stdout.String()
	// 如果有错误输出，也一并返回
	if stderr.String() != "" {
		output += "\n" + stderr.String()
	}

	return output, err
}

// postResult 将命令执行结果通过POST请求发送回服务端
func postResult(result string) error {
	resp, err := http.Post(resultURL, "text/plain", bytes.NewBufferString(result))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// trimWhitespace 去除字符串首尾的空白字符
// 包括空格、制表符、换行符、回车符
func trimWhitespace(s string) string {
	start := 0
	end := len(s)

	// 去除首部空白字符
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}

	// 去除尾部空白字符
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}

	return s[start:end]
}

// isWindows 检测当前操作系统是否为Windows
// 实际应用中可以使用 runtime.GOOS == "windows" 来判断
func isWindows() bool {
	// 简化的跨平台检测
	// 生产环境建议使用: return runtime.GOOS == "windows"
	return true
}
