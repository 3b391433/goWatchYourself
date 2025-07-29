package utils

import (
	"regexp"
	"testing"
)

// Doc2Markdown 将文档中的 [zx ? xz] 格式替换为纯文本内容
func Doc2Markdown(doc string) string {
	re := regexp.MustCompile(`\[zx\s+(.+?)\s+xz\]`)

	result := re.ReplaceAllStringFunc(doc, func(match string) string {
		submatch := re.FindStringSubmatch(match)
		if len(submatch) < 2 {
			return match
		}

		content := submatch[1]

		return content
	})

	return result
}

func TestDoc2Markdown(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "单个标记替换",
			input:    "这是一个[zx 测试 xz]文档",
			expected: "这是一个测试文档",
		},
		{
			name:     "多个标记替换",
			input:    "果树需要种植到未[zx 开垦 xz]的地面上。果树也可以种植在[zx 温室 xz]里。",
			expected: "果树需要种植到未开垦的地面上。果树也可以种植在温室里。",
		},
		{
			name:     "复杂文本",
			input:    "果树需要种植到未[zx 开垦 xz]的地面上。果树也可以种植在[zx 温室 xz]里，中间的土地或周围边界处都可以种植。如果把果树种在温室里或姜岛上，完全长成后它们全年都会结果实，也不会随[zx 季节 xz]变换颜色。",
			expected: "果树需要种植到未开垦的地面上。果树也可以种植在温室里，中间的土地或周围边界处都可以种植。如果把果树种在温室里或姜岛上，完全长成后它们全年都会结果实，也不会随季节变换颜色。",
		},
		{
			name:     "没有标记的文本",
			input:    "这是一个普通的文档，没有任何特殊标记。",
			expected: "这是一个普通的文档，没有任何特殊标记。",
		},
		{
			name:     "空字符串",
			input:    "",
			expected: "",
		},
		{
			name:     "只包含标记",
			input:    "[zx 内容 xz]",
			expected: "内容",
		},
		{
			name:     "多个空格的标记",
			input:    "这是[zx  多个空格  xz]的测试",
			expected: "这是多个空格的测试",
		},
		{
			name:     "标记中包含特殊字符",
			input:    "这是[zx 特殊字符!@#$%^&*() xz]测试",
			expected: "这是特殊字符!@#$%^&*()测试",
		},
		{
			name:     "标记中包含数字",
			input:    "版本[zx 1.2.3 xz]已发布",
			expected: "版本1.2.3已发布",
		},
		{
			name:     "标记中包含中英文混合",
			input:    "这是[zx Hello World 世界 xz]的例子",
			expected: "这是Hello World 世界的例子",
		},
		{
			name:     "相邻的标记",
			input:    "[zx 第一个 xz][zx 第二个 xz]标记",
			expected: "第一个第二个标记",
		},
		{
			name:     "嵌套在其他文本中的多个标记",
			input:    "开始[zx 第一 xz]中间部分[zx 第二 xz]结束[zx 第三 xz]完成",
			expected: "开始第一中间部分第二结束第三完成",
		},
		{
			name:     "标记格式不完整（缺少结束）",
			input:    "这是[zx 不完整的标记",
			expected: "这是[zx 不完整的标记",
		},
		{
			name:     "标记格式不完整（缺少开始）",
			input:    "这是不完整 xz]的标记",
			expected: "这是不完整 xz]的标记",
		},
		{
			name:     "错误的标记格式",
			input:    "这是[zy 错误格式 xz]的标记",
			expected: "这是[zy 错误格式 xz]的标记",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Doc2Markdown(tt.input)
			if result != tt.expected {
				t.Errorf("Doc2Markdown() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestDoc2MarkdownWithRealExample 使用真实示例进行测试
func TestDoc2MarkdownWithRealExample(t *testing.T) {
	input := `果树需要种植到未[zx 开垦 xz]的地面上。果树也可以种植在[zx 温室 xz]里，中间的土地或周围边界处都可以种植。如果把果树种在温室里或姜岛上，完全长成后它们全年都会结果实，也不会随[zx 季节 xz]变换颜色。`
	
	expected := `果树需要种植到未开垦的地面上。果树也可以种植在温室里，中间的土地或周围边界处都可以种植。如果把果树种在温室里或姜岛上，完全长成后它们全年都会结果实，也不会随季节变换颜色。`
	
	result := Doc2Markdown(input)
	
	if result != expected {
		t.Errorf("真实示例测试失败:\n输入: %s\n期望: %s\n实际: %s", input, expected, result)
	}
}

// BenchmarkDoc2Markdown 性能测试
func BenchmarkDoc2Markdown(b *testing.B) {
	input := "果树需要种植到未[zx 开垦 xz]的地面上。果树也可以种植在[zx 温室 xz]里，中间的土地或周围边界处都可以种植。如果把果树种在温室里或姜岛上，完全长成后它们全年都会结果实，也不会随[zx 季节 xz]变换颜色。"
	
	for i := 0; i < b.N; i++ {
		Doc2Markdown(input)
	}
}

// TestDoc2MarkdownConcurrency 并发安全性测试
func TestDoc2MarkdownConcurrency(t *testing.T) {
	input := "这是[zx 并发测试 xz]的内容"
	expected := "这是并发测试的内容"
	
	// 启动多个goroutine同时调用函数
	done := make(chan bool, 10)
	
	for i := 0; i < 10; i++ {
		go func() {
			result := Doc2Markdown(input)
			if result != expected {
				t.Errorf("并发测试失败: got %v, want %v", result, expected)
			}
			done <- true
		}()
	}
	
	// 等待所有goroutine完成
	for i := 0; i < 10; i++ {
		<-done
	}
}