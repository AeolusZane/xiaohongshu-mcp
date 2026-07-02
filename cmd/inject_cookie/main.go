// 打开可见浏览器 → 用户手动登录小红书 → 自动提取 cookie 注入指定服务端
//
// 用法:
//
//	# 注入本地容器
//	go run ./cmd/inject_cookie/ -server http://localhost:18060
//
//	# 注入远程服务
//	go run ./cmd/inject_cookie/ -server https://mcp.example.com/acc1
//
// 也可编译为独立二进制: go build -o inject_cookie ./cmd/inject_cookie/
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

func main() {
	server := flag.String("server", "http://localhost:18060", "服务端地址（如 http://localhost:18060 或 https://mcp.example.com/acc1）")
	flag.Parse()

	baseURL := strings.TrimRight(*server, "/")

	// 1. 启动可见浏览器（非无头），打开小红书
	fmt.Println("正在启动浏览器...")
	launcherURL := launcher.New().Headless(false).MustLaunch()
	browser := rod.New().ControlURL(launcherURL).MustConnect()
	defer browser.Close()

	_ = browser.MustPage("https://www.xiaohongshu.com").MustWaitStable()
	fmt.Println("✅ 浏览器已打开小红书")
	fmt.Println("👉 请在浏览器中手动登录，登录完成后回到这里按 Enter...")
	fmt.Scanln()

	// 2. 提取 cookie
	cookies, err := browser.GetCookies()
	if err != nil {
		fmt.Fprintf(os.Stderr, "提取 cookie 失败: %v\n", err)
		os.Exit(1)
	}

	var xhsCookies []*proto.NetworkCookie
	for _, c := range cookies {
		if c.Domain == ".xiaohongshu.com" || c.Domain == "www.xiaohongshu.com" ||
			c.Domain == "edith.xiaohongshu.com" || c.Domain == "creator.xiaohongshu.com" {
			xhsCookies = append(xhsCookies, c)
		}
	}
	fmt.Printf("✅ 提取到 %d 个小🍠 cookie\n", len(xhsCookies))

	// 3. 注入服务端
	data, _ := json.Marshal(xhsCookies)
	body := map[string]json.RawMessage{"cookies": data}
	jsonBody, _ := json.Marshal(body)

	injectURL := baseURL + "/api/v1/login/cookies"
	resp, err := http.Post(injectURL, "application/json", bytes.NewReader(jsonBody))
	if err != nil {
		fmt.Fprintf(os.Stderr, "注入失败(网络): %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		fmt.Printf("✅ cookie 已注入 %s\n", baseURL)
	} else {
		var result map[string]any
		json.NewDecoder(resp.Body).Decode(&result)
		fmt.Fprintf(os.Stderr, "❌ 注入失败: %v\n", result)
		os.Exit(1)
	}

	// 4. 验证登录状态（等待服务端 Chromium 就绪）
	fmt.Println("正在验证登录状态...")
	time.Sleep(5 * time.Second)

	verifyURL := baseURL + "/api/v1/login/status"
	resp2, err := http.Get(verifyURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "验证失败(网络): %v\n", err)
		os.Exit(1)
	}
	defer resp2.Body.Close()

	var status map[string]any
	json.NewDecoder(resp2.Body).Decode(&status)
	if data, ok := status["data"].(map[string]any); ok {
		if loggedIn, ok := data["is_logged_in"].(bool); ok && loggedIn {
			fmt.Println("✅ 登录验证成功！")
			return
		}
		fmt.Println("⚠️ 登录验证未通过，cookie 可能已过期或无效")
		fmt.Printf("   响应: %+v\n", status)
	}
}
