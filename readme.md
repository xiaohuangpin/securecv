# SecureCV - Construction Site Safety Detection Package

<p align="center">
  <img src="logo.png" alt="Construction Site Safety Detection Example" width="600"/>
</p>

<strong>[中文](./README_zh.md) | English</strong>

SecureCV is a powerful Go-based package designed for automated construction site safety hazard detection using AI vision models. It leverages OpenAI-compatible APIs to identify and visualize potential safety risks in construction environments.

## 🚀 Features

- **AI-Powered Detection**: Automatically identifies construction site safety hazards using vision models
- **Multi-Model Support**: Compatible with OpenAI API 
- **Visual Annotation**: Draws bounding boxes around detected hazards with labels
- **Batch Processing**: Process multiple images concurrently with async support
- **Flexible Output**: Returns both annotated images and structured JSON results
- **Easy Integration**: Simple API for seamless integration into existing systems

## 📦 Installation

```bash
go get github.com/xiaohuangpin/securecv
```

## 🔧 Quick Start

### Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "github.com/xiaohuangpin/securecv"
)

func main() {
    // Initialize the client
    apiKey := "your-api-key"
    baseURL := "https://api.openai.com/v1/"  // or Zhipu AI endpoint
    model := "gpt-4-vision-preview"          // or "GLM-4.6V-Flash"
    
    examples := []string{"未固定的高空作业平台", "裸露的带电电缆"}
    client := securecv.NewMultClient(apiKey, baseURL, model, examples, "simhei.ttf", 13)
    
    // Process a single image
    ctx := context.Background()
    result, err := client.Infer(ctx, "construction_site.jpg", true)
    if err != nil {
        panic(err)
    }
    
    // Save the annotated image
    securecv.SaveBase64ToJPG(result.ImageBase64, "output.jpg")
    fmt.Println("Detected hazards:")
    fmt.Println(result.LabelText)
}
```

### Batch Processing

```go
// Process multiple images
imagePaths := []string{"site1.jpg", "site2.jpg", "site3.jpg"}
results := client.BatchInfer(imagePaths, true)

// Or process asynchronously
asyncResults := client.BatchInferAsync(imagePaths, true)
```

## 🛠️ API Reference

### [NewMultClient]

Creates a new SecureCV client instance.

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

**Parameters:**
- `apiKey`: Your API key for the vision model service
- `baseURL`: Base URL for the API endpoint
- `modelName`: Name of the vision model to use
- `examples`: Example hazard descriptions for the prompt
- `fontPath`: Path to Chinese font file for annotations
- `fontSize`: Font size for labels

### [Infer]

Process a single image for safety hazard detection.

```go
func (c *MultClient) Infer(
    ctx context.Context,
    imagePath string,
    isLabel bool
) (InferenceResult, error)
```

**Returns:**
```go
type InferenceResult struct {
    ImageBase64 string  // Base64 encoded annotated image
    LabelText   string  // Text description of detected hazards
}
```



## 📊 Example Results

<div align="center">
<img src="image\6.jpg" alt="输入前" />
<span style="font-size: 2em; margin: 0 20px;"> ➡️ </span>
<img src="image\result1.png" alt="输入后" />
</div>


## 🔒 Security Considerations

- API keys should be stored securely (environment variables or secret management)
- Images are sent to external AI services - ensure compliance with privacy regulations
- Consider implementing rate limiting for production usage

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License 

## 🙏 Acknowledgments

- OpenAI for the vision API capabilities
- Zhipu AI for Chinese language model support
- Go community for excellent image processing libraries

## 📞 Support

For issues, questions, or contributions, please open an issue on GitHub or contact the maintainers.



