package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"regexp"
	"strings"

	"golang.org/x/image/draw"
)

const (
	jpegQuality = 75

	maxWidth  = 1240
	maxHeight = 1754
)

func main() {
	if len(os.Args) < 2 {
		fmt.Printf(
			"Uso:\n"+
				"  %s arquivo.html\n"+
				"  %s arquivo.html -url\n"+
				"  %s arquivo.html -url https://exemplo.com/imagem_{n}.{ext}\n"+
				"  %s arquivo.html -remove\n",
			os.Args[0],
			os.Args[0],
			os.Args[0],
			os.Args[0],
		)
		os.Exit(1)
	}

	htmlFile := os.Args[1]
	mode := ""
	replaceURL := ""

	if len(os.Args) >= 3 {
		mode = os.Args[2]
	}

	if mode != "" && mode != "-url" && mode != "-remove" {
		fmt.Println("Modo invalido.")
		fmt.Println("Use -url ou -remove")
		os.Exit(1)
	}

	if mode == "-url" && len(os.Args) >= 4 {
		replaceURL = os.Args[3]
	}

	data, err := os.ReadFile(htmlFile)
	if err != nil {
		panic(err)
	}

	html := string(data)
	resultHTML := html

	// Procura URLs do tipo:
	//
	// url(data:image/png;base64,...)
	// url("data:image/png;base64,...")
	// url('data:image/jpeg;base64,...')
	re := regexp.MustCompile(
		`(?is)url\(\s*["']?(data:image/([a-zA-Z0-9.+-]+);base64,([^"')]+))["']?\s*\)`,
	)

	matches := re.FindAllStringSubmatch(html, -1)

	if len(matches) == 0 {
		fmt.Println("Nenhuma imagem data:image encontrada.")

		if mode == "-url" || mode == "-remove" {
			err = os.WriteFile(
				"resultado.html",
				[]byte(html),
				0644,
			)

			if err != nil {
				panic(err)
			}

			fmt.Println("HTML gerado: resultado.html")
		}

		return
	}

	fmt.Printf("Encontradas %d imagem(ns).\n\n", len(matches))

	exportedImages := 0

	for i, match := range matches {
		fullURL := match[0]
		imageType := strings.ToLower(match[2])

		if mode == "-remove" {
			resultHTML = strings.Replace(
				resultHTML,
				fullURL,
				"none",
				1,
			)

			continue
		}

		base64Data := match[3]

		// Remove espaços e quebras de linha do Base64.
		base64Data = strings.Map(func(r rune) rune {
			switch r {
			case ' ', '\n', '\r', '\t':
				return -1
			default:
				return r
			}
		}, base64Data)

		imageData, err := base64.StdEncoding.DecodeString(base64Data)
		if err != nil {
			fmt.Printf(
				"Erro decodificando imagem %d: %v\n",
				i+1,
				err,
			)
			continue
		}

		originalSize := len(imageData)

		compressedData, info, err := compressImage(
			imageData,
			imageType,
		)

		if err != nil {
			fmt.Printf(
				"Erro comprimindo imagem %d: %v\n",
				i+1,
				err,
			)
			continue
		}

		extension := extensionForMime(imageType)

		filename := fmt.Sprintf(
			"imagem_%d.%s",
			i+1,
			extension,
		)

		err = os.WriteFile(
			filename,
			compressedData,
			0644,
		)

		if err != nil {
			fmt.Printf(
				"Erro salvando %s: %v\n",
				filename,
				err,
			)
			continue
		}

		exportedImages++

		if mode == "-url" {
			replacementTarget := filename

			if replaceURL != "" {
				replacementTarget = buildReplaceTarget(
					replaceURL,
					i+1,
					extension,
				)
			}

			resultHTML = strings.Replace(
				resultHTML,
				fullURL,
				fmt.Sprintf(
					`url("%s")`,
					replacementTarget,
				),
				1,
			)
		}

		finalSize := len(compressedData)

		reduction := 0.0

		if originalSize > 0 {
			reduction = (1 -
				float64(finalSize)/float64(originalSize)) * 100
		}

		fmt.Printf("Imagem: %s\n", filename)

		fmt.Printf(
			"  Dimensão original: %dx%d\n",
			info.OriginalWidth,
			info.OriginalHeight,
		)

		fmt.Printf(
			"  Dimensão final:    %dx%d\n",
			info.FinalWidth,
			info.FinalHeight,
		)

		if info.Resized {
			fmt.Println("  Redimensionada:    sim")
		} else {
			fmt.Println("  Redimensionada:    não")
		}

		fmt.Printf(
			"  Tamanho original:  %s\n",
			formatBytes(originalSize),
		)

		fmt.Printf(
			"  Tamanho final:     %s\n",
			formatBytes(finalSize),
		)

		if reduction > 0 {
			fmt.Printf(
				"  Redução:            %.2f%%\n",
				reduction,
			)
		} else {
			fmt.Printf(
				"  Redução:            nenhuma (%.2f%%)\n",
				reduction,
			)
		}

		fmt.Println()
	}

	if mode == "-url" || mode == "-remove" {
		err = os.WriteFile(
			"resultado.html",
			[]byte(resultHTML),
			0644,
		)

		if err != nil {
			panic(err)
		}

		fmt.Println("HTML gerado: resultado.html")
	}

	fmt.Printf("Imagens exportadas: %d\n", exportedImages)
}

type ImageInfo struct {
	OriginalWidth  int
	OriginalHeight int
	FinalWidth     int
	FinalHeight    int
	Resized        bool
}

func compressImage(
	data []byte,
	imageType string,
) ([]byte, ImageInfo, error) {

	switch imageType {

	case "jpeg", "jpg":
		return compressJPEG(data)

	case "png":
		return compressPNG(data)

	default:
		// GIF, WebP, AVIF, SVG etc.
		// Mantém os dados originais.
		return data, ImageInfo{}, nil
	}
}

func compressJPEG(data []byte) ([]byte, ImageInfo, error) {
	img, err := jpeg.Decode(bytes.NewReader(data))

	if err != nil {
		return nil, ImageInfo{}, fmt.Errorf(
			"erro decodificando JPEG: %w",
			err,
		)
	}

	img, info := resizeIfNeeded(img)

	var buffer bytes.Buffer

	err = jpeg.Encode(
		&buffer,
		img,
		&jpeg.Options{
			Quality: jpegQuality,
		},
	)

	if err != nil {
		return nil, ImageInfo{}, fmt.Errorf(
			"erro codificando JPEG: %w",
			err,
		)
	}

	// Se não houve resize e a nova versão ficou maior,
	// mantém o arquivo original.
	if !info.Resized && buffer.Len() >= len(data) {
		return data, info, nil
	}

	return buffer.Bytes(), info, nil
}

func compressPNG(data []byte) ([]byte, ImageInfo, error) {
	img, err := png.Decode(bytes.NewReader(data))

	if err != nil {
		return nil, ImageInfo{}, fmt.Errorf(
			"erro decodificando PNG: %w",
			err,
		)
	}

	img, info := resizeIfNeeded(img)

	var buffer bytes.Buffer

	encoder := png.Encoder{
		CompressionLevel: png.BestCompression,
	}

	err = encoder.Encode(
		&buffer,
		img,
	)

	if err != nil {
		return nil, ImageInfo{}, fmt.Errorf(
			"erro codificando PNG: %w",
			err,
		)
	}

	// Se houve resize, usamos obrigatoriamente a versão nova.
	// Se não houve, só usamos se ela realmente ficou menor.
	if !info.Resized && buffer.Len() >= len(data) {
		return data, info, nil
	}

	return buffer.Bytes(), info, nil
}

func resizeIfNeeded(img image.Image) (image.Image, ImageInfo) {
	bounds := img.Bounds()

	originalWidth := bounds.Dx()
	originalHeight := bounds.Dy()

	info := ImageInfo{
		OriginalWidth:  originalWidth,
		OriginalHeight: originalHeight,
		FinalWidth:     originalWidth,
		FinalHeight:    originalHeight,
		Resized:        false,
	}

	// Não amplia imagens menores.
	if originalWidth <= maxWidth &&
		originalHeight <= maxHeight {
		return img, info
	}

	// Calcula a escala necessária para caber dentro
	// de 1240x1754 sem deformar.
	scaleWidth := float64(maxWidth) /
		float64(originalWidth)

	scaleHeight := float64(maxHeight) /
		float64(originalHeight)

	scale := scaleWidth

	if scaleHeight < scale {
		scale = scaleHeight
	}

	newWidth := int(
		float64(originalWidth) * scale,
	)

	newHeight := int(
		float64(originalHeight) * scale,
	)

	// Segurança contra dimensões inválidas.
	if newWidth < 1 {
		newWidth = 1
	}

	if newHeight < 1 {
		newHeight = 1
	}

	dst := image.NewRGBA(
		image.Rect(
			0,
			0,
			newWidth,
			newHeight,
		),
	)

	// CatmullRom oferece qualidade alta para redução
	// de imagens destinadas a PDF.
	draw.CatmullRom.Scale(
		dst,
		dst.Bounds(),
		img,
		img.Bounds(),
		draw.Over,
		nil,
	)

	info.FinalWidth = newWidth
	info.FinalHeight = newHeight
	info.Resized = true

	return dst, info
}

func extensionForMime(mime string) string {
	switch mime {

	case "jpeg", "jpg":
		return "jpg"

	case "png":
		return "png"

	case "gif":
		return "gif"

	case "webp":
		return "webp"

	case "svg+xml":
		return "svg"

	case "avif":
		return "avif"

	default:
		return "bin"
	}
}

func buildReplaceTarget(base string, imageIndex int, ext string) string {
	result := strings.ReplaceAll(
		base,
		"{n}",
		fmt.Sprintf("%d", imageIndex),
	)

	result = strings.ReplaceAll(
		result,
		"{ext}",
		ext,
	)

	return result
}

func formatBytes(size int) string {
	const (
		KB = 1024
		MB = KB * 1024
	)

	switch {

	case size >= MB:
		return fmt.Sprintf(
			"%.2f MB",
			float64(size)/MB,
		)

	case size >= KB:
		return fmt.Sprintf(
			"%.2f KB",
			float64(size)/KB,
		)

	default:
		return fmt.Sprintf(
			"%d bytes",
			size,
		)
	}
}