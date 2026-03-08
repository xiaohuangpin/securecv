# SecureCV - 工地现场安全检测包

<p align="center">
  <img src="logo.png" alt="Construction Site Safety Detection Example" width="600"/>
</p>

SecureCV 是一个基于 Go 语言的强大工具包，专为使用 AI 视觉模型自动检测工地现场安全隐患而设计。它利用与 OpenAI 兼容的 API 来识别和可视化建筑环境中的潜在安全风险。

## 🚀 功能特性

- **AI 驱动检测**：使用视觉模型自动识别工地安全隐患
- **多模型支持**：兼容 OpenAI API 的多模态大模型，注意必须是多模态大模型
- **可视化标注**：在检测到的危险区域绘制边界框并添加中文标签
- **批量处理**：支持并发处理多张图片，提供异步处理功能
- **灵活输出**：同时返回标注图片和结构化 JSON 结果
- **易于集成**：简洁的 API 设计，便于集成到现有系统中

## 📦 安装方式

```bash
go get github.com/xiaohuangpin/securecv
```

## 🔧 快速开始

### 基础使用

```go
package main

import (
    "context"
    "fmt"
    "github.com/xiaohuangpin/securecv"
)

func main() {
    // 初始化客户端
    apiKey := "your-api-key"
    baseURL := "https://api.openai.com/v1/"  // 或智谱 AI 端点
    model := "gpt-4-vision-preview"          // 或 "GLM-4.6V-Flash"
    
    examples := []string{"未固定的高空作业平台", "裸露的带电电缆"}
    client := securecv.NewMultClient(apiKey, baseURL, model, examples, "simhei.ttf", 13)
    
    // 处理单张图片
    ctx := context.Background()
    result, err := client.Infer(ctx, "construction_site.jpg", true)
    if err != nil {
        panic(err)
    }
    
    // 保存标注后的图片
    securecv.SaveBase64ToJPG(result.ImageBase64, "output.jpg")
    fmt.Println("检测到的安全隐患:")
    fmt.Println(result.LabelText)
}
```

### 批量处理

```go
// 处理多张图片
imagePaths := []string{"site1.jpg", "site2.jpg", "site3.jpg"}
results := client.BatchInfer(imagePaths, true)

// 或异步处理
asyncResults := client.BatchInferAsync(imagePaths, true)
```

## 🛠️ API 参考

### [NewMultClient](file://c:\Users\admin\Desktop\securecv\securecv.go#L75-L139)

创建新的 SecureCV 客户端实例。

```go
func NewMultClient(
    apiKey string,
    baseURL string,
    modelName string,
    examples []string,
    fontPath string,
    fontSize int
) *MultClient
```

**参数说明:**
- `apiKey`: 视觉模型服务的 API 密钥
- `baseURL`: API 端点的基础 URL
- `modelName`: 要使用的视觉模型名称
- `examples`: 提示词中的示例危险描述
- `fontPath`: 用于标注的中文字体文件路径
- `fontSize`: 标签字体大小

### [Infer](file://c:\Users\admin\Desktop\securecv\securecv.go#L305-L352)

处理单张图片进行安全隐患检测。

```go
func (c *MultClient) Infer(
    ctx context.Context,
    imagePath string,
    isLabel bool
) (InferenceResult, error)
```

**返回值:**
```go
type InferenceResult struct {
    ImageBase64 string  // Base64 编码的标注图片
    LabelText   string  // 检测到的危险描述文本
}
```


## 📊 示例结果

<div align="center">
<img src="image\6.jpg" alt="输入前" />
<span style="font-size: 2em; margin: 0 20px;"> ➡️ </span>
<img src="image\result1.png" alt="输入后" />
</div>


## 模型兼容性（目前测试过的模型）

| 供应商 | 模型 | 基础 URL |
|--------|------|----------|
| OpenAI | gpt-4-vision-preview, gpt-4o | https://api.openai.com/v1/ |
| 智谱 AI | GLM-4.6V-Flash, GLM-4V | https://open.bigmodel.cn/api/paas/v4/ |


- **支持格式**: JPEG, PNG, GIF, BMP

## 🔒 安全注意事项

- API 密钥应安全存储（环境变量或密钥管理）
- 图片会发送到外部 AI 服务 - 确保符合隐私法规
- 生产环境中考虑实施速率限制

## 🤝 贡献指南

1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 发起 Pull Request

## 📄 许可证

本项目采用 MIT 许可证

## 🙏 致谢

- OpenAI 提供视觉 API 功能
- 智谱 AI 提供中文语言模型支持
- Go 社区提供优秀的图像处理库

## 📞 技术支持

如有问题、疑问或贡献建议，请在 GitHub 上提交 Issue 或联系维护者。