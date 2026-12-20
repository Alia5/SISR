//go:build windows

package battery

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"testing"
)

func TestIcon(t *testing.T) {
	ico, err := Icon(Level{Name: "Steam Controller", Percent: 42, State: Charging})
	if err != nil {
		t.Fatalf("Icon() error = %v", err)
	}

	if len(ico) < 6 {
		t.Fatalf("ICO is %d bytes long", len(ico))
	}
	if reserved, kind := binary.LittleEndian.Uint16(ico[0:]), binary.LittleEndian.Uint16(ico[2:]); reserved != 0 || kind != 1 {
		t.Fatalf("ICO header reserved = %d, type = %d, want 0, 1", reserved, kind)
	}
	count := int(binary.LittleEndian.Uint16(ico[4:]))
	if count != len(icoLogicalSizes) {
		t.Fatalf("ICO contains %d images, want %d", count, len(icoLogicalSizes))
	}

	wantOffset := 6 + 16*count
	for i, logicalSize := range icoLogicalSizes {
		entry := ico[6+16*i : 6+16*(i+1)]
		size := 2 * logicalSize
		if int(entry[0]) != size || int(entry[1]) != size {
			t.Errorf("image %d is %dx%d, want %dx%d", i, entry[0], entry[1], size, size)
		}
		if planes, bpp := binary.LittleEndian.Uint16(entry[4:]), binary.LittleEndian.Uint16(entry[6:]); planes != 1 || bpp != 32 {
			t.Errorf("image %d has %d planes and %d bpp, want 1 and 32", i, planes, bpp)
		}
		length := int(binary.LittleEndian.Uint32(entry[8:]))
		offset := int(binary.LittleEndian.Uint32(entry[12:]))
		if offset != wantOffset || offset+length > len(ico) {
			t.Fatalf("image %d at %d with %d bytes, want it at %d within %d bytes", i, offset, length, wantOffset, len(ico))
		}
		wantOffset += length

		img, err := png.Decode(bytes.NewReader(ico[offset : offset+length]))
		if err != nil {
			t.Fatalf("image %d is no valid PNG: %v", i, err)
		}
		if got := img.Bounds().Size(); got != image.Pt(size, size) {
			t.Errorf("image %d PNG is %v, want %dx%d", i, got, size, size)
		}
		// every 2x2 block is a single pixel of the icon designed at the logical size
		for y := 0; y < size; y += 2 {
			for x := 0; x < size; x += 2 {
				c := img.At(x, y)
				for _, p := range []image.Point{{x + 1, y}, {x, y + 1}, {x + 1, y + 1}} {
					if img.At(p.X, p.Y) != c {
						t.Fatalf("image %d: pixel %v differs from %v", i, p, image.Pt(x, y))
					}
				}
			}
		}
	}
	if wantOffset != len(ico) {
		t.Errorf("ICO is %d bytes long, images end at %d", len(ico), wantOffset)
	}
}

func TestTextFitsAllPercentages(t *testing.T) {
	for _, size := range icoLogicalSizes {
		available := size - 2*iconPadding(size)
		for percent := range 101 {
			text, err := fitText(strconv.Itoa(percent), size)
			if err != nil {
				t.Fatalf("fitText(%d, %d) error = %v", percent, size, err)
			}
			ink := inkBounds(text)
			if ink.Empty() || ink.Dx() > available || ink.Dy() > available {
				t.Fatalf("size %d, %d%%: text is %dx%d, want at most %dx%d", size, percent, ink.Dx(), ink.Dy(), available, available)
			}
			if ink.Dy() < size/4 {
				t.Errorf("size %d, %d%%: text is only %d pixels high", size, percent, ink.Dy())
			}
		}
	}
}

func TestNumbersBelow100UseTheSameFont(t *testing.T) {
	for _, size := range icoLogicalSizes {
		height, err := twoDigitFontHeight(size)
		if err != nil {
			t.Fatal(err)
		}
		for number := range 100 {
			label := strconv.Itoa(number)
			text, err := fitText(label, size)
			if err != nil {
				t.Fatal(err)
			}
			reference, err := textMask(label, height)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(text.Pix, reference.Pix) || text.Rect != reference.Rect {
				t.Errorf("size %d: %q is not rendered with the shared font height %d", size, label, height)
			}
		}

		_, hundred, err := fit("100", size, size)
		if err != nil {
			t.Fatal(err)
		}
		if hundred > height {
			t.Errorf("size %d: 100 uses a larger font (%d) than the numbers below 100 (%d)", size, hundred, height)
		}
	}
}

func TestTwoDigitFontHeightIsTheLargestFitting(t *testing.T) {
	for _, size := range icoLogicalSizes {
		height, err := twoDigitFontHeight(size)
		if err != nil {
			t.Fatal(err)
		}
		if height >= size {
			continue
		}
		fitsAll := true
		for number := range 100 {
			mask, err := textMask(strconv.Itoa(number), height+1)
			if err != nil {
				t.Fatal(err)
			}
			fitsAll = fitsAll && fitsIcon(mask, size)
		}
		if fitsAll {
			t.Errorf("size %d: all numbers below 100 also fit with font height %d, got %d", size, height+1, height)
		}
	}
}

func TestRenderIcon(t *testing.T) {
	// 6x4 block of ink with full coverage inside a larger mask
	text := image.NewAlpha(image.Rect(0, 0, 12, 10))
	for y := 3; y < 7; y++ {
		for x := 2; x < 8; x++ {
			text.SetAlpha(x, y, color.Alpha{A: 255})
		}
	}
	img := renderIcon(text, Level{Percent: 85}, 16)

	checks := []struct {
		name string
		p    image.Point
		want color.NRGBA
	}{
		{"rounded corner", image.Pt(0, 0), color.NRGBA{}},
		{"rounded corner", image.Pt(15, 15), color.NRGBA{}},
		{"badge", image.Pt(1, 1), normalColor},
		{"badge", image.Pt(14, 14), normalColor},
		{"text top left", image.Pt(5, 6), textColor},
		{"text bottom right", image.Pt(10, 9), textColor},
		{"left of text", image.Pt(4, 6), normalColor},
		{"below text", image.Pt(5, 10), normalColor},
	}
	for _, c := range checks {
		if got := img.NRGBAAt(c.p.X, c.p.Y); got != c.want {
			t.Errorf("%s at %v = %v, want %v", c.name, c.p, got, c.want)
		}
	}
}

func TestBackgroundColor(t *testing.T) {
	tests := []struct {
		level Level
		want  color.NRGBA
	}{
		{Level{Percent: 85}, normalColor},
		{Level{Percent: 21}, normalColor},
		{Level{Percent: 20}, lowColor},
		{Level{Percent: 0}, lowColor},
		{Level{Percent: 10, State: Charging}, chargingColor},
		{Level{Percent: 100, State: Charged}, chargingColor},
	}
	for _, tt := range tests {
		if got := backgroundColor(tt.level); got != tt.want {
			t.Errorf("backgroundColor(%+v) = %v, want %v", tt.level, got, tt.want)
		}
	}
}

func TestOver(t *testing.T) {
	bg := color.NRGBA{R: 0x30, G: 0x30, B: 0x30, A: 0xff}
	tests := []struct {
		dst      color.NRGBA
		coverage uint8
		want     color.NRGBA
	}{
		{bg, 0, bg},
		{bg, 255, textColor},
		{bg, 128, color.NRGBA{R: 0x97, G: 0x97, B: 0x97, A: 0xff}},
		{color.NRGBA{}, 128, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 128}},
		{color.NRGBA{}, 0, color.NRGBA{}},
	}
	for _, tt := range tests {
		if got := over(tt.dst, textColor, tt.coverage); got != tt.want {
			t.Errorf("over(%v, white, %d) = %v, want %v", tt.dst, tt.coverage, got, tt.want)
		}
	}
}
