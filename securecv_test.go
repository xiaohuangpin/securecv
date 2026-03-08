package securecv

import (
	"context"
	"fmt"
	"testing"
)

func TestXxx(t *testing.T) {
	apiKey := "40d63b64ed374134a0b3asdab24c6e3963b0.jZy5E9Q37TUXmSXX"
	baseURL := "https://open.bigmodel.cn/api/paas/v4/"
	modelname := "GLM-4.6V-Flash"
	imagepath := "image/6.jpg"
	examples := []string{"未固定的高空作业平台", "裸露的带电电缆"}
	client := NewMultClient(apiKey, baseURL, modelname, examples, "simhei.ttf", 13)
	ctx := context.Background()
	results, err := client.Infer(ctx, imagepath, true)
	if err != nil {
		fmt.Printf("图片 %s 处理失败: %v", imagepath, err)
	}
	//fmt.Println(results)

	outputFilename := "test.png"
	SaveBase64ToJPG(results.ImageBase64, outputFilename)
	fmt.Println("成功！图片已保存为:", outputFilename)

	/*
		t.Run("test1", func(t *testing.T) {
			client := NewMultClient(apiKey, baseURL, modelname, examples, "simhei.ttf", 13)
			ctx := context.Background()
			results, err := client.Infer(ctx, imagepath, true)
			if err != nil {
				fmt.Printf("图片 %s 处理失败: %v", imagepath, err)
			}
			//fmt.Println(results)

			outputFilename := "test.png"
			SaveBase64ToJPG(results.ImageBase64, outputFilename)
			fmt.Println("成功！图片已保存为:", outputFilename)
		})
	*/

}
