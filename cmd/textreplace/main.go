package main

import (
	"bufio"
	"fmt"
	"goWatchYourself/utils"
	"os"
	"strings"
)

func main() {
	fmt.Println("=== 文本替换工具 ===")
	fmt.Println("功能：将 [zx ? xz] 格式替换为 /{t:?,b:随机数,c:随机} 格式")
	fmt.Println()
	
	if len(os.Args) > 1 && os.Args[1] == "--example" {
		showExample()
		return
	}
	
	fmt.Println("请输入要处理的文本（输入 'quit' 退出）：")
	
	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		fmt.Print("\n> ")
		if !scanner.Scan() {
			break
		}
		
		input := strings.TrimSpace(scanner.Text())
		
		if input == "quit" || input == "exit" {
			fmt.Println("再见!")
			break
		}
		
		if input == "" {
			fmt.Println("请输入有效的文本内容")
			continue
		}
		
		if input == "--example" {
			showExample()
			continue
		}
		
		// 处理文本
		result := utils.ProcessText(input)
		
		fmt.Println("\n--- 处理结果 ---")
		fmt.Printf("原始文本: %s\n", input)
		fmt.Printf("替换后:   %s\n", result)
	}
}

func showExample() {
	fmt.Println("\n=== 示例 ===")
	exampleText := "果树需要种植到未[zx 开垦 xz]的地面上。果树也可以种植在[zx 温室 xz]里，中间的土地或周围边界处都可以种植。如果把果树种在温室里或姜岛上，完全长成后它们全年都会结果实，也不会随[zx 季节 xz]变换颜色。"
	
	result := utils.ProcessText(exampleText)
	
	fmt.Printf("原始文本:\n%s\n\n", exampleText)
	fmt.Printf("替换后:\n%s\n", result)
}