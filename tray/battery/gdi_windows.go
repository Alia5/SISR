//go:build windows

package battery

import (
	"errors"
	"fmt"
	"image"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdi32 = windows.NewLazySystemDLL("gdi32.dll")

	procCreateCompatibleDC    = gdi32.NewProc("CreateCompatibleDC")
	procCreateDIBSection      = gdi32.NewProc("CreateDIBSection")
	procCreateFontW           = gdi32.NewProc("CreateFontW")
	procDeleteDC              = gdi32.NewProc("DeleteDC")
	procDeleteObject          = gdi32.NewProc("DeleteObject")
	procGdiFlush              = gdi32.NewProc("GdiFlush")
	procGetTextExtentPoint32W = gdi32.NewProc("GetTextExtentPoint32W")
	procSelectObject          = gdi32.NewProc("SelectObject")
	procSetBkMode             = gdi32.NewProc("SetBkMode")
	procSetTextColor          = gdi32.NewProc("SetTextColor")
	procTextOutW              = gdi32.NewProc("TextOutW")

	fontFaceName, _ = windows.UTF16PtrFromString("Segoe UI")
)

const (
	fontWeight         = 700 // FW_BOLD
	defaultCharset     = 1
	antialiasedQuality = 4
	bkModeTransparent  = 1
	biRGB              = 0
	dibRGBColors       = 0
)

type textExtent struct {
	cx, cy int32
}

type bitmapInfoHeader struct {
	size          uint32
	width         int32
	height        int32
	planes        uint16
	bitCount      uint16
	compression   uint32
	sizeImage     uint32
	xPelsPerMeter int32
	yPelsPerMeter int32
	clrUsed       uint32
	clrImportant  uint32
}

type bitmapInfo struct {
	header bitmapInfoHeader
	colors [1]uint32
}

// renders s with the icon font and returns its coverage mask, height is the height of the characters in pixels
// the text is surrounded by a margin, so glyphs reaching beyond their cell are not clipped
func textMask(s string, height int) (*image.Alpha, error) {
	text, err := windows.UTF16FromString(s)
	if err != nil {
		return nil, err
	}
	text = text[:len(text)-1] // without the terminating NUL
	if len(text) == 0 {
		return image.NewAlpha(image.Rectangle{}), nil
	}

	dc, _, err := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC failed: %w", err)
	}
	defer procDeleteDC.Call(dc) // nolint:errcheck

	font, _, err := procCreateFontW.Call(
		uintptr(-height), 0, 0, 0, fontWeight, 0, 0, 0,
		defaultCharset, 0, 0, antialiasedQuality, 0,
		uintptr(unsafe.Pointer(fontFaceName)),
	)
	if font == 0 {
		return nil, fmt.Errorf("CreateFontW failed: %w", err)
	}
	defer procDeleteObject.Call(font) // nolint:errcheck
	oldFont, _, _ := procSelectObject.Call(dc, font)
	defer procSelectObject.Call(dc, oldFont) // nolint:errcheck

	var extent textExtent
	ok, _, err := procGetTextExtentPoint32W.Call(
		dc, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)), uintptr(unsafe.Pointer(&extent)),
	)
	if ok == 0 || extent.cx <= 0 || extent.cy <= 0 {
		return nil, fmt.Errorf("GetTextExtentPoint32W failed: %w", err)
	}
	margin := max(height/4, 2)
	width, rows := int(extent.cx)+2*margin, int(extent.cy)+2*margin

	bits, bitmap, err := createDIB(dc, width, rows)
	if err != nil {
		return nil, err
	}
	defer procDeleteObject.Call(bitmap) // nolint:errcheck
	oldBitmap, _, _ := procSelectObject.Call(dc, bitmap)
	defer procSelectObject.Call(dc, oldBitmap) // nolint:errcheck

	// white text on black: the brightness of a pixel is the coverage of the text
	pixels := unsafe.Slice((*byte)(bits), width*rows*4)
	clear(pixels)
	_, _, _ = procSetBkMode.Call(dc, bkModeTransparent)
	_, _, _ = procSetTextColor.Call(dc, 0x00ffffff)
	ok, _, err = procTextOutW.Call(
		dc, uintptr(margin), uintptr(margin), uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)),
	)
	if ok == 0 {
		return nil, fmt.Errorf("TextOutW failed: %w", err)
	}
	_, _, _ = procGdiFlush.Call()

	mask := image.NewAlpha(image.Rect(0, 0, width, rows))
	for i := range mask.Pix {
		mask.Pix[i] = max(pixels[4*i], pixels[4*i+1], pixels[4*i+2])
	}
	return mask, nil
}

// creates a top-down 32-bit DIB section and returns its pixels and handle
func createDIB(dc uintptr, width, height int) (unsafe.Pointer, uintptr, error) {
	info := bitmapInfo{header: bitmapInfoHeader{
		width:       int32(width),
		height:      -int32(height),
		planes:      1,
		bitCount:    32,
		compression: biRGB,
	}}
	info.header.size = uint32(unsafe.Sizeof(info.header))
	var bits unsafe.Pointer
	bitmap, _, err := procCreateDIBSection.Call(
		dc, uintptr(unsafe.Pointer(&info)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0,
	)
	if bitmap == 0 {
		return nil, 0, fmt.Errorf("CreateDIBSection failed: %w", err)
	}
	if bits == nil {
		_, _, _ = procDeleteObject.Call(bitmap)
		return nil, 0, errors.New("CreateDIBSection returned no pixel memory")
	}
	return bits, bitmap, nil
}
