//go:build windows

package battery

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"sync"
)

// Windows loads tray icons at the regular icon size (SM_CXICON) but displays them at the small icon size
// (SM_CXSMICON), which is half of it. Frames are therefore drawn at half their size and scaled up 2x,
// so the digits stay crisp when Windows scales them down again. Covers display scales from 100% to 300%
var icoLogicalSizes = []int{16, 20, 24, 28, 32, 36, 40, 48}

var (
	textColor     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	normalColor   = color.NRGBA{R: 0x30, G: 0x30, B: 0x30, A: 0xff}
	lowColor      = color.NRGBA{R: 0xc6, G: 0x28, B: 0x28, A: 0xff}
	chargingColor = color.NRGBA{R: 0x2e, G: 0x7d, B: 0x32, A: 0xff}
)

const (
	lowPercent    = 20
	minFontHeight = 6
)

func Icon(level Level) ([]byte, error) {
	label := strconv.Itoa(level.Percent)
	frames := make([]icoFrame, 0, len(icoLogicalSizes))
	for _, size := range icoLogicalSizes {
		text, err := fitText(label, size)
		if err != nil {
			return nil, err
		}
		data, err := encodePNG(scaleUp2x(renderIcon(text, level, size)))
		if err != nil {
			return nil, err
		}
		frames = append(frames, icoFrame{size: 2 * size, png: data})
	}
	return encodeICO(frames), nil
}

var (
	twoDigitFontHeightsMu sync.Mutex
	twoDigitFontHeights   = map[int]int{}
)

// all numbers below 100 share one font size, so they look alike
func fitText(label string, size int) (*image.Alpha, error) {
	if len(label) < 3 {
		height, err := twoDigitFontHeight(size)
		if err != nil {
			return nil, err
		}
		return textMask(label, height)
	}
	mask, _, err := fit(label, size, size)
	return mask, err
}

// largest font height at which every number below 100 fits on an icon of the given size
func twoDigitFontHeight(size int) (int, error) {
	twoDigitFontHeightsMu.Lock()
	defer twoDigitFontHeightsMu.Unlock()
	if height, ok := twoDigitFontHeights[size]; ok {
		return height, nil
	}

	height := size
	for ; height > minFontHeight; height-- {
		allFit := true
		for number := range 100 {
			mask, err := textMask(strconv.Itoa(number), height)
			if err != nil {
				return 0, err
			}
			if !fitsIcon(mask, size) {
				allFit = false
				break
			}
		}
		if allFit {
			break
		}
	}
	twoDigitFontHeights[size] = height
	return height, nil
}

func fit(label string, size, height int) (*image.Alpha, int, error) {
	for ; ; height-- {
		mask, err := textMask(label, height)
		if err != nil {
			return nil, 0, err
		}
		if height <= minFontHeight || fitsIcon(mask, size) {
			return mask, height, nil
		}
	}
}

func fitsIcon(mask *image.Alpha, size int) bool {
	available := size - 2*iconPadding(size)
	ink := inkBounds(mask)
	return ink.Dx() <= available && ink.Dy() <= available
}

func iconPadding(size int) int {
	return max(size/16, 1)
}

func renderIcon(text *image.Alpha, level Level, size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	background := backgroundColor(level)
	for y := range size {
		for x := range size {
			if insideBadge(x, y, size) {
				img.SetNRGBA(x, y, background)
			}
		}
	}

	ink := inkBounds(text)
	origin := image.Pt((size-ink.Dx())/2, (size-ink.Dy())/2)
	for y := ink.Min.Y; y < ink.Max.Y; y++ {
		for x := ink.Min.X; x < ink.Max.X; x++ {
			coverage := text.AlphaAt(x, y).A
			if coverage == 0 {
				continue
			}
			px, py := origin.X+x-ink.Min.X, origin.Y+y-ink.Min.Y
			img.SetNRGBA(px, py, over(img.NRGBAAt(px, py), textColor, coverage))
		}
	}
	return img
}

func backgroundColor(level Level) color.NRGBA {
	switch {
	case level.State == Charging || level.State == Charged:
		return chargingColor
	case level.Percent <= lowPercent:
		return lowColor
	default:
		return normalColor
	}
}

// reports whether the center of pixel (x, y) is inside the rounded badge
func insideBadge(x, y, size int) bool {
	radius := float64(size) / 8
	px, py := float64(x)+0.5, float64(y)+0.5
	dx := max(radius-px, 0, px-(float64(size)-radius))
	dy := max(radius-py, 0, py-(float64(size)-radius))
	return dx*dx+dy*dy <= radius*radius
}

func over(dst, src color.NRGBA, coverage uint8) color.NRGBA {
	srcAlpha := uint32(src.A) * uint32(coverage) / 255
	dstAlpha := uint32(dst.A) * (255 - srcAlpha) / 255
	alpha := srcAlpha + dstAlpha
	if alpha == 0 {
		return color.NRGBA{}
	}
	mix := func(s, d uint8) uint8 {
		return uint8((uint32(s)*srcAlpha + uint32(d)*dstAlpha) / alpha)
	}
	return color.NRGBA{R: mix(src.R, dst.R), G: mix(src.G, dst.G), B: mix(src.B, dst.B), A: uint8(alpha)}
}

// bounds of all pixels of mask with a non-zero coverage
func inkBounds(mask *image.Alpha) image.Rectangle {
	var ink image.Rectangle
	bounds := mask.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if mask.AlphaAt(x, y).A != 0 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return ink
}

func scaleUp2x(img *image.NRGBA) *image.NRGBA {
	bounds := img.Bounds()
	scaled := image.NewNRGBA(image.Rect(0, 0, bounds.Dx()*2, bounds.Dy()*2))
	for y := range scaled.Bounds().Dy() {
		for x := range scaled.Bounds().Dx() {
			scaled.SetNRGBA(x, y, img.NRGBAAt(bounds.Min.X+x/2, bounds.Min.Y+y/2))
		}
	}
	return scaled
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type icoFrame struct {
	size int
	png  []byte
}

func encodeICO(frames []icoFrame) []byte {
	const headerLen, entryLen = 6, 16

	ico := make([]byte, 0, headerLen+entryLen*len(frames))
	ico = binary.LittleEndian.AppendUint16(ico, 0) // reserved
	ico = binary.LittleEndian.AppendUint16(ico, 1) // image type: icon
	ico = binary.LittleEndian.AppendUint16(ico, uint16(len(frames)))

	offset := headerLen + entryLen*len(frames)
	for _, frame := range frames {
		dimension := byte(frame.size)
		if frame.size >= 256 {
			dimension = 0 // 0 means 256 pixels
		}
		ico = append(ico, dimension, dimension, 0, 0)   // width, height, palette size, reserved
		ico = binary.LittleEndian.AppendUint16(ico, 1)  // color planes
		ico = binary.LittleEndian.AppendUint16(ico, 32) // bits per pixel
		ico = binary.LittleEndian.AppendUint32(ico, uint32(len(frame.png)))
		ico = binary.LittleEndian.AppendUint32(ico, uint32(offset))
		offset += len(frame.png)
	}
	for _, frame := range frames {
		ico = append(ico, frame.png...)
	}
	return ico
}
