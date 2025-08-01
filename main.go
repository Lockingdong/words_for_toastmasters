package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
)

func main() {
	words := []string{
		"robot", "alien", "teacher", "chef", "pirate", "princess", "detective", "superhero", "baby", "wizard",
		"jungle", "school", "space", "island", "mountain", "castle", "beach", "cave", "forest", "city",
		"banana", "book", "balloon", "key", "phone", "chocolate", "hat", "treasure", "camera", "map",
		"run", "dance", "sing", "fall", "fly", "swim", "build", "laugh", "hide", "draw",
		"dream", "love", "mistake", "secret", "fear", "hope", "surprise", "friendship", "magic", "happiness",
	}

	fontPath := "fonts/NotoSans-Regular.ttf"
	outputDir := "word_images"
	os.MkdirAll(outputDir, 0755)

	fontBytes, err := os.ReadFile(fontPath)
	if err != nil {
		log.Fatalf("讀取字型失敗: %v", err)
	}
	f, err := freetype.ParseFont(fontBytes)
	if err != nil {
		log.Fatalf("解析字型失敗: %v", err)
	}

	for _, word := range words {
		err := createImage(word, filepath.Join(outputDir, word+".png"), f)
		if err != nil {
			log.Printf("⚠️ %s 產生失敗: %v", word, err)
		}
	}
	log.Println("✅ 所有圖片已產生完畢！")
}

func createImage(text string, filename string, fontData *truetype.Font) error {
	const imgW, imgH = 500, 500
	const fontSize = 80

	// 建立黑底圖片
	rgba := image.NewRGBA(image.Rect(0, 0, imgW, imgH))
	draw.Draw(rgba, rgba.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)

	// 建立 freetype context
	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(fontData)
	c.SetFontSize(fontSize)
	c.SetClip(rgba.Bounds())
	c.SetDst(rgba)
	c.SetSrc(image.NewUniform(color.White))
	c.SetHinting(font.HintingFull)

	// 計算文字寬度置中
	opts := &truetype.Options{Size: fontSize}
	face := truetype.NewFace(fontData, opts)
	width := calcTextWidth(face, text)
	x := (imgW - width) / 2
	y := imgH/2 + int(c.PointToFixed(fontSize)>>8)/2
	pt := freetype.Pt(x, y)

	_, err := c.DrawString(text, pt)
	if err != nil {
		return err
	}

	// 儲存為 PNG
	outFile, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer outFile.Close()
	return png.Encode(outFile, rgba)
}

// 幫助函式：計算文字寬度
func calcTextWidth(face font.Face, text string) int {
	width := 0
	for _, x := range text {
		a, _ := face.GlyphAdvance(x)
		width += int(a.Round())
	}
	return width
}
