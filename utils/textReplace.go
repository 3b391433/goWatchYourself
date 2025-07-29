package utils

import (
	"math/rand"
	"regexp"
	"strconv"
	"time"
)

// ReplaceZXFormat 将文本中的 [zx ? xz] 格式替换为 /{t:?,b:随机数,c:随机} 格式
func ReplaceZXFormat(text string) string {
	// 初始化随机数生成器
	rand.Seed(time.Now().UnixNano())
	
	// 创建正则表达式来匹配 [zx ? xz] 格式
	re := regexp.MustCompile(`\[zx\s+(.+?)\s+xz\]`)
	
	// 使用正则表达式替换所有匹配的内容
	result := re.ReplaceAllStringFunc(text, func(match string) string {
		// 提取中间的内容
		submatch := re.FindStringSubmatch(match)
		if len(submatch) < 2 {
			return match // 如果没有匹配到内容，返回原文
		}
		
		content := submatch[1]
		randomNum := rand.Intn(10000) // 生成0-9999的随机数
		
		// 返回新的格式
		return "/{t:" + content + ",b:" + strconv.Itoa(randomNum) + ",c:随机}"
	})
	
	return result
}

// ProcessText 处理文本的主函数
func ProcessText(originalText string) string {
	return ReplaceZXFormat(originalText)
}