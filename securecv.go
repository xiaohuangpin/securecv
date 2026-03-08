package securecv

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"log"
	"math"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type DetectionResult struct {
	BBox2d []int  `json:"bbox_2d"`
	Label  string `json:"label"`
}

type InferenceResult struct {
	ImageBase64 string
	LabelText   string
}

func EncodePath(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

func EncodeImage(img image.Image) (string, error) {
	buf := new(bytes.Buffer)
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Src)

	if err := jpeg.Encode(buf, rgba, &jpeg.Options{Quality: 95}); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func ReverseNormalizeBox(box [4]int, imgWidth, imgHeight int) [4]int {
	dimensions := [4]int{imgWidth, imgHeight, imgWidth, imgHeight}
	var result [4]int
	for i, v := range box {
		val := float64(v)
		clamped := math.Max(0, math.Min(1000.0, val))
		result[i] = int((clamped / 1000.0) * float64(dimensions[i]))
	}
	//log.Println(result)
	return result
}

type MultClient struct {
	client       *openai.Client
	model        string
	systemPrompt string
	fontDrawer   *font.Drawer
}

func NewMultClient(apiKey, baseURL, modelName string, examples []string, fontPath string, fontSize int) *MultClient {
	Client := openai.NewClient(
		option.WithAPIKey(apiKey), // defaults to os.LookupEnv("OPENAI_API_KEY")
		option.WithBaseURL(baseURL),
	)

	exampleStr := "如" + strings.Join(examples, "、")

	systemPrompt := fmt.Sprintf(`
		**角色**：
		你是一名工地驻场安全员。

		**目标（一步一步执行）**：
		1. 识别图像中所有安全隐患
		2. 为每个安全隐患标注其2D边界框坐标
		3. 用中文描述这些安全隐患,%s

		**要求**：
		1. 坐标格式为 [x1, y1, x2, y2]
		2. 输出格式：JSON

		**json格式案列**：
		[
			{
				"bbox_2d": [120, 85, 340, 290],
				"label": "对应的隐患描述"
			},
			{
				"bbox_2d": [450, 210, 620, 500],
				"label": "对应的隐患描述"
			}
		]`, exampleStr)

	var f font.Face
	fontBytes, err := os.ReadFile(fontPath)

	if err != nil {
		log.Printf("警告: 字体文件加载失败 (%v), 使用默认字体", err)

	} else {
		parsedFont, err := opentype.Parse(fontBytes)
		if err != nil {
			log.Printf("警告: 字体解析失败 (%v)", err)
		} else {
			f, err = opentype.NewFace(parsedFont, &opentype.FaceOptions{
				Size:    float64(fontSize),
				DPI:     72,
				Hinting: font.HintingNone,
			})
			if err != nil {
				log.Printf("警告: 创建FontFace失败 (%v)", err)
			}
		}
	}

	return &MultClient{
		client:       &Client,
		model:        modelName,
		systemPrompt: systemPrompt,
		fontDrawer: &font.Drawer{
			Face: f,
		},
	}

}

func IdentifyType(input string) (string, error) {
	input = strings.TrimSpace(input)
	u, err := url.ParseRequestURI(input)
	if err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		return input, nil
	}
	imgBase64, err := EncodePath(input)
	if err != nil {
		return "", fmt.Errorf("非url或者图片路径: %w", err)
	}
	return imgBase64, nil
}

func (c *MultClient) SecureCheck(ctx context.Context, img string) ([]DetectionResult, error) {

	imgBase64, err := IdentifyType(img)
	if err != nil {
		return nil, fmt.Errorf("读取图片失败: %w", err)
	}

	dataURI := fmt.Sprintf("data:image/jpeg;base64,%s", imgBase64)

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(c.systemPrompt),
		openai.UserMessage([]openai.ChatCompletionContentPartUnionParam{
			openai.ImageContentPart(openai.ChatCompletionContentPartImageImageURLParam{
				URL:    dataURI,
				Detail: "high",
			}),
			openai.TextContentPart("请找出图片中涉及的安全隐患"),
		}),
	}

	resp, err := c.client.Chat.Completions.New(
		ctx,
		openai.ChatCompletionNewParams{
			Model:    c.model,
			Messages: messages,
			ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{
				OfJSONObject: &shared.ResponseFormatJSONObjectParam{},
			},
		},
	)

	if err != nil {
		return nil, fmt.Errorf("模型推理失败: %w", err)
	}

	content := resp.Choices[0].Message.Content
	log.Printf("模型输出: %s", content)

	var results []DetectionResult
	if err := json.Unmarshal([]byte(content), &results); err == nil {
		return results, nil
	}

	var wrapper struct {
		Results []DetectionResult `json:"results"`
	}
	if err := json.Unmarshal([]byte(content), &wrapper); err == nil && len(wrapper.Results) > 0 {
		return wrapper.Results, nil
	}

	log.Printf("无法解析JSON为预期格式: %v", err)
	return results, nil
}

func (c *MultClient) VisualizeBoxes(img image.Image, boxes [][]int, labels []string) (image.Image, error) {

	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, img, bounds.Min, draw.Src)

	boxColor := color.RGBA{255, 0, 0, 255} // 边框
	//fillColor := color.RGBA{255, 0, 0, 30}  // 填充
	textColor := color.RGBA{255, 0, 0, 255} // 文字

	for i, box := range boxes {
		if len(box) != 4 {
			continue
		}

		normBox := [4]int{box[0], box[1], box[2], box[3]}
		realBox := ReverseNormalizeBox(normBox, bounds.Dx(), bounds.Dy())
		x1, y1, x2, y2 := realBox[0], realBox[1], realBox[2], realBox[3]

		//fillRect(rgba, x1, y1, x2, y2, fillColor)

		drawRect(rgba, x1, y1, x2, y2, 2, boxColor)

		if i < len(labels) && c.fontDrawer.Face != nil {
			label := labels[i]
			c.fontDrawer.Dst = rgba
			c.fontDrawer.Src = image.NewUniform(textColor)

			textX := x1 + 2
			textY := y1 - 2

			if textY < 15 {
				textY = y1 + 15
			}

			c.fontDrawer.Dot = fixed.Point26_6{
				X: fixed.I(textX),
				Y: fixed.I(textY),
			}
			c.fontDrawer.DrawString(label)
		}
	}

	return rgba, nil
}

func drawRect(img *image.RGBA, x1, y1, x2, y2, width int, c color.Color) {
	for i := 0; i < width; i++ {
		// 上
		drawLine(img, x1, y1+i, x2, y1+i, c)
		// 下
		drawLine(img, x1, y2-i, x2, y2-i, c)
		// 左
		drawLine(img, x1+i, y1, x1+i, y2, c)
		// 右
		drawLine(img, x2-i, y1, x2-i, y2, c)
	}
}

func drawLine(img *image.RGBA, x1, y1, x2, y2 int, c color.Color) {
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	if y1 > y2 {
		y1, y2 = y2, y1
	}

	for x := x1; x <= x2; x++ {
		for y := y1; y <= y2; y++ {
			if x >= img.Bounds().Min.X && x < img.Bounds().Max.X && y >= img.Bounds().Min.Y && y < img.Bounds().Max.Y {
				img.Set(x, y, c)
			}
		}
	}
}

func fillRect(img *image.RGBA, x1, y1, x2, y2 int, c color.Color) {
	for x := x1; x <= x2; x++ {
		for y := y1; y <= y2; y++ {
			// 混合颜色 (简单的透明度混合)
			if x >= img.Bounds().Min.X && x < img.Bounds().Max.X && y >= img.Bounds().Min.Y && y < img.Bounds().Max.Y {
				// 获取底层颜色
				bg := img.RGBAAt(x, y)
				// 计算混合比例
				alpha := float64(c.(color.RGBA).A) / 255.0
				invAlpha := 1.0 - alpha

				newR := uint8(float64(c.(color.RGBA).R)*alpha + float64(bg.R)*invAlpha)
				newG := uint8(float64(c.(color.RGBA).G)*alpha + float64(bg.G)*invAlpha)
				newB := uint8(float64(c.(color.RGBA).B)*alpha + float64(bg.B)*invAlpha)

				img.SetRGBA(x, y, color.RGBA{R: newR, G: newG, B: newB, A: 255})
			}
		}
	}
}

func (c *MultClient) Infer(ctx context.Context, imagePath string, isLabel bool) (InferenceResult, error) {

	file, err := os.Open(imagePath)
	if err != nil {
		return InferenceResult{}, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return InferenceResult{}, err
	}

	results, err := c.SecureCheck(ctx, imagePath)
	if err != nil {
		return InferenceResult{}, err
	}

	boxes := make([][]int, len(results))
	labels := make([]string, len(results))
	for i, r := range results {
		boxes[i] = r.BBox2d
		labels[i] = r.Label
	}

	var outputImg image.Image = img
	if isLabel && len(boxes) > 0 {
		outputImg, err = c.VisualizeBoxes(img, boxes, labels)
		if err != nil {
			log.Printf("可视化失败: %v", err)
		}
	}

	base64Str, err := EncodeImage(outputImg)
	if err != nil {
		return InferenceResult{}, err
	}

	var labelBuilder strings.Builder
	for i, lbl := range labels {
		labelBuilder.WriteString(fmt.Sprintf("%d.%s\n", i+1, lbl))
	}

	return InferenceResult{
		ImageBase64: base64Str,
		LabelText:   labelBuilder.String(),
	}, nil
}

func (c *MultClient) BatchInferAsync(imagePaths []string, isLabel bool) []InferenceResult {
	results := make([]InferenceResult, len(imagePaths))
	var wg sync.WaitGroup

	wg.Add(len(imagePaths))

	for i, path := range imagePaths {
		go func(idx int, p string) {
			defer wg.Done()

			ctx := context.Background()
			res, err := c.Infer(ctx, p, isLabel)
			if err != nil {
				log.Printf("图片 %s 处理失败: %v", p, err)
				return
			}
			results[idx] = res
		}(i, path)
	}

	wg.Wait()
	return results
}

func (c *MultClient) BatchInfer(imagePaths []string, isLabel bool) []InferenceResult {
	results := make([]InferenceResult, len(imagePaths))

	for i, path := range imagePaths {
		ctx := context.Background()

		res, err := c.Infer(ctx, path, isLabel)

		if err != nil {
			log.Printf("图片 %s 处理失败: %v", path, err)
			continue
		}

		results[i] = res
	}

	return results
}

func SaveBase64ToJPG(base64Str string, filename string) error {

	if idx := strings.Index(base64Str, ","); idx != -1 {
		base64Str = base64Str[idx+1:]
	}

	decodedData, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		return fmt.Errorf("base64 解码失败：%w", err)
	}

	imgReader := bytes.NewReader(decodedData)

	img, format, err := image.Decode(imgReader)
	if err != nil {
		return fmt.Errorf("图片解码失败：%w", err)
	}

	fmt.Printf("成功解析图片，格式：%s, 尺寸：%dx%d\n", format, img.Bounds().Dx(), img.Bounds().Dy())

	outFile, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建文件失败：%w", err)
	}
	defer outFile.Close()

	err = jpeg.Encode(outFile, img, &jpeg.Options{Quality: 90})
	if err != nil {
		fmt.Println(err)
	}

	return nil
}

/*
func main() {
	apiKey := "40d63b64easdasd374134a0b3b24c6e3963b0.jZy5E9Q37TUXmSXX"
	baseURL := "https://open.bigmodel.cn/api/paas/v4/"
	modelname := "GLM-4.6V-Flash"
	imagepath := "image/6.jpg"
	//imagelist := []string{"image/9.jpg", "image/8.jpg"}
	examples := []string{"未固定的高空作业平台", "裸露的带电电缆"}
	client := NewMultClient(apiKey, baseURL, modelname, examples, "simhei.ttf", 13)
	ctx := context.Background()
	results, err := client.Infer(ctx, imagepath, true)
	if err != nil {
		log.Printf("图片 %s 处理失败: %v", imagepath, err)
	}
	//fmt.Println(results)

	outputFilename := "test.png"
	SaveBase64ToJPG(results.ImageBase64, outputFilename)
	fmt.Println("成功！图片已保存为:", outputFilename)
}
*/
