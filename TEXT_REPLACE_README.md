# 文本替换工具

这个工具可以将文本中的 `[zx ? xz]` 格式替换为 `/{t:?,b:随机数,c:随机}` 格式。

## 功能说明

- **输入格式**: `[zx 内容 xz]`
- **输出格式**: `/{t:内容,b:随机数,c:随机}`
- **随机数范围**: 0-9999

## 使用方法

### 1. Web界面（推荐）

启动Web服务器：
```bash
go run main.go
```

然后在浏览器中访问：
- 主页: http://localhost:8080/
- 文本替换工具: http://localhost:8080/textreplace

### 2. 命令行工具

#### 查看示例：
```bash
go run cmd/textreplace/main.go --example
```

#### 或使用构建好的可执行文件：
```bash
./textreplace-cli --example
```

#### 交互式使用：
```bash
go run cmd/textreplace/main.go
```

然后按提示输入文本，输入 `quit` 或 `exit` 退出。

### 3. API调用

发送POST请求到 `/textreplace` 端点：

```bash
curl -X POST http://localhost:8080/textreplace \
  -H "Content-Type: application/json" \
  -d '{"text":"果树需要种植到未[zx 开垦 xz]的地面上。"}'
```

## 示例

### 输入文本：
```
果树需要种植到未[zx 开垦 xz]的地面上。果树也可以种植在[zx 温室 xz]里，中间的土地或周围边界处都可以种植。如果把果树种在温室里或姜岛上，完全长成后它们全年都会结果实，也不会随[zx 季节 xz]变换颜色。
```

### 输出文本：
```
果树需要种植到未/{t:开垦,b:4613,c:随机}的地面上。果树也可以种植在/{t:温室,b:9975,c:随机}里，中间的土地或周围边界处都可以种植。如果把果树种在温室里或姜岛上，完全长成后它们全年都会结果实，也不会随/{t:季节,b:7791,c:随机}变换颜色。
```

## 技术实现

- **语言**: Go
- **Web框架**: Gin
- **正则表达式**: `\[zx\s+(.+?)\s+xz\]`
- **替换模板**: `/{t:内容,b:随机数,c:随机}`

## 文件结构

```
├── utils/
│   ├── textReplace.go          # 核心替换逻辑
│   └── ...
├── method/
│   ├── textReplace.go          # Web API处理
│   └── ...
├── models/
│   ├── textReplace.go          # 数据模型
│   └── ...
├── cmd/textreplace/
│   └── main.go                 # 命令行工具
├── initialize/template/
│   └── textreplace.gohtml      # Web界面模板
└── textreplace-cli             # 构建的可执行文件
```

## 扩展功能

可以轻松扩展以支持：
- 自定义随机数范围
- 不同的输出格式
- 批量文件处理
- 更复杂的文本替换规则