package handler

import (
	"bytes"
	"encoding/binary"
	"image"
	_ "image/gif" // 注册 GIF 解码
	"image/jpeg"  // 注册 JPEG 解码并用于编码缩略图
	_ "image/png" // 注册 PNG 解码
	"os"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/bmp" // 注册 BMP 解码
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff" // 注册 TIFF 解码

	"github.com/rs/zerolog"
)

// 支持压缩的图片扩展名（与原 disintegration/imaging 支持的格式一致）
var compressibleExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
	".tif": true, ".tiff": true, ".bmp": true,
}

// 判断是否支持压缩
func SupportCompress(filename string) bool {
	return compressibleExts[strings.ToLower(filepath.Ext(filename))]
}

// CompressImage 接收图片路径并进行压缩
// 返回错误信息
func CompressImage(log zerolog.Logger, originImagePath string, thumbImagePath string, quality int) error {
	log.Debug().Msgf("start compressing image, originImagePath=%s, quality=%d", originImagePath, quality)

	data, err := os.ReadFile(originImagePath)
	if err != nil {
		log.Error().Msgf("failed to open image: %v", err)
		return err
	}

	originImage, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Error().Msgf("failed to decode image: %v", err)
		return err
	}

	thumbImageFile, err := os.Create(thumbImagePath)
	if err != nil {
		log.Error().Msgf("failed to create thumb image: %v", err)
		return err
	}
	defer thumbImageFile.Close()

	// 按 EXIF 方向校正后等比缩放到宽 600，编码为 JPEG（默认质量 95 与原实现一致）
	oriented := applyExifOrientation(data, originImage)
	compressedImage := resizeToWidth(oriented, 600)
	if err = jpeg.Encode(thumbImageFile, compressedImage, &jpeg.Options{Quality: 95}); err != nil {
		log.Error().Msgf("failed to save image: %v", err)
		os.Remove(thumbImagePath)
		return err
	}

	log.Debug().Msgf("compressing image finished, originImagePath=%s, quality=%d", originImagePath, quality)
	return nil
}

// resizeToWidth 等比缩放到指定宽度
func resizeToWidth(src image.Image, width int) image.Image {
	b := src.Bounds()
	height := int(float64(b.Dy())*float64(width)/float64(b.Dx()) + 0.5)
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

// applyExifOrientation 按 JPEG EXIF 的 Orientation 标记旋转/翻转图像（EXIF 仅 JPEG 支持）
func applyExifOrientation(data []byte, img image.Image) image.Image {
	switch jpegExifOrientation(data) {
	case 2:
		return flipH(img)
	case 3:
		return rotate180(img)
	case 4:
		return flipV(img)
	case 5:
		return flipH(rotate90(img))
	case 6:
		return rotate90(img)
	case 7:
		return flipV(rotate90(img))
	case 8:
		return rotate270(img)
	}
	return img
}

// jpegExifOrientation 从 JPEG 字节流解析 IFD0 中的 Orientation(0x0112) 标签，
// 非 JPEG、无 EXIF 或解析异常时返回 1（不旋转）；段数量限制防恶意文件
func jpegExifOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	pos := 2
	for i := 0; i < 32 && pos+4 <= len(data); i++ {
		if data[pos] != 0xFF {
			return 1
		}
		for pos < len(data) && data[pos] == 0xFF { // 跳过填充字节
			pos++
		}
		if pos >= len(data) {
			return 1
		}
		marker := data[pos]
		pos++
		if marker == 0xDA { // SOS：进入图像数据，不再有 EXIF
			return 1
		}
		if marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7) { // 无长度字段的段
			continue
		}
		if pos+2 > len(data) {
			return 1
		}
		segLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
		if segLen < 2 || pos+segLen > len(data) {
			return 1
		}
		seg := data[pos+2 : pos+segLen]
		pos += segLen
		if marker == 0xE1 && len(seg) > 8 && bytes.Equal(seg[:6], []byte("Exif\x00\x00")) {
			if o := parseTIFFOrientation(seg[6:]); o >= 1 && o <= 8 {
				return o
			}
			return 1
		}
	}
	return 1
}

// parseTIFFOrientation 解析 EXIF TIFF 头中 IFD0 的 Orientation 标签
func parseTIFFOrientation(exif []byte) int {
	if len(exif) < 8 {
		return 1
	}
	var bo binary.ByteOrder = binary.LittleEndian
	switch {
	case exif[0] == 'I' && exif[1] == 'I':
	case exif[0] == 'M' && exif[1] == 'M':
		bo = binary.BigEndian
	default:
		return 1
	}
	if bo.Uint16(exif[2:4]) != 42 {
		return 1
	}
	ifd0 := int(bo.Uint32(exif[4:8]))
	if ifd0 <= 0 || ifd0+2 > len(exif) {
		return 1
	}
	n := int(bo.Uint16(exif[ifd0 : ifd0+2]))
	for i := 0; i < n; i++ {
		off := ifd0 + 2 + i*12
		if off+12 > len(exif) {
			return 1
		}
		entry := exif[off : off+12]
		if bo.Uint16(entry[0:2]) == 0x0112 && bo.Uint16(entry[2:4]) == 3 { // Orientation, SHORT
			return int(bo.Uint16(entry[8:10]))
		}
	}
	return 1
}

func toRGBA(src image.Image) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)
	return dst
}

// rotate90 顺时针旋转 90°
func rotate90(src image.Image) image.Image {
	s := toRGBA(src)
	b := s.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dy(), b.Dx()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.Set(b.Dy()-1-y, x, s.RGBAAt(x, y))
		}
	}
	return dst
}

// rotate270 逆时针旋转 90°
func rotate270(src image.Image) image.Image {
	s := toRGBA(src)
	b := s.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dy(), b.Dx()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.Set(y, b.Dx()-1-x, s.RGBAAt(x, y))
		}
	}
	return dst
}

func rotate180(src image.Image) image.Image {
	s := toRGBA(src)
	b := s.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.Set(b.Dx()-1-x, b.Dy()-1-y, s.RGBAAt(x, y))
		}
	}
	return dst
}

// flipH 水平翻转
func flipH(src image.Image) image.Image {
	s := toRGBA(src)
	b := s.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.Set(b.Dx()-1-x, y, s.RGBAAt(x, y))
		}
	}
	return dst
}

// flipV 垂直翻转
func flipV(src image.Image) image.Image {
	s := toRGBA(src)
	b := s.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.Set(x, b.Dy()-1-y, s.RGBAAt(x, y))
		}
	}
	return dst
}
