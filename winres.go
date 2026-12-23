package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type icoFrame struct {
	width      byte // 0 means 256
	height     byte // 0 means 256
	colorCount byte
	reserved   byte
	planes     uint16
	bitCount   uint16
	data       []byte
}

// loadIconFrames reads frames from a .ico file or converts a .png file into multi-size PNG-in-ICO frames.
// SVG files are rejected with an actionable error message because pure Go stdlib has no W3C SVG rasterizer.
func loadIconFrames(iconPath string) ([]icoFrame, error) {
	ext := strings.ToLower(filepath.Ext(iconPath))
	if ext == ".svg" {
		return nil, fmt.Errorf("SVG icons cannot be embedded directly into Windows executables without an external rasterizer; provide a .png or .ico file instead (%s)", iconPath)
	}
	raw, err := os.ReadFile(iconPath)
	if err != nil {
		return nil, err
	}
	switch ext {
	case ".ico":
		return parseICOFrames(raw)
	case ".png":
		return convertPNGToICOFrames(raw)
	default:
		return nil, fmt.Errorf("unsupported Windows icon format %q (expected .ico or .png): %s", ext, iconPath)
	}
}

func parseICOFrames(raw []byte) ([]icoFrame, error) {
	if len(raw) < 6 {
		return nil, fmt.Errorf("invalid .ico file: header too short (%d bytes)", len(raw))
	}
	reserved := binary.LittleEndian.Uint16(raw[0:2])
	typ := binary.LittleEndian.Uint16(raw[2:4])
	count := int(binary.LittleEndian.Uint16(raw[4:6]))
	if reserved != 0 || typ != 1 || count <= 0 {
		return nil, fmt.Errorf("invalid .ico header (reserved=%d type=%d count=%d)", reserved, typ, count)
	}
	if len(raw) < 6+count*16 {
		return nil, fmt.Errorf("invalid .ico file: directory truncated")
	}

	frames := make([]icoFrame, 0, count)
	for i := 0; i < count; i++ {
		off := 6 + i*16
		bytesInRes := int(binary.LittleEndian.Uint32(raw[off+8 : off+12]))
		imgOff := int(binary.LittleEndian.Uint32(raw[off+12 : off+16]))
		if bytesInRes <= 0 || imgOff < 0 || imgOff+bytesInRes > len(raw) {
			return nil, fmt.Errorf("invalid .ico frame %d bounds (offset=%d size=%d len=%d)", i, imgOff, bytesInRes, len(raw))
		}
		payload := make([]byte, bytesInRes)
		copy(payload, raw[imgOff:imgOff+bytesInRes])
		frames = append(frames, icoFrame{
			width:      raw[off+0],
			height:     raw[off+1],
			colorCount: raw[off+2],
			reserved:   raw[off+3],
			planes:     binary.LittleEndian.Uint16(raw[off+4 : off+6]),
			bitCount:   binary.LittleEndian.Uint16(raw[off+6 : off+8]),
			data:       payload,
		})
	}
	return frames, nil
}

// convertPNGToICOFrames decodes a PNG and emits crisp 16, 32, 48, and 256 px PNG-in-ICO frames.
// Windows Vista+ natively reads PNG payloads inside RT_ICON resources.
func convertPNGToICOFrames(raw []byte) ([]icoFrame, error) {
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("failed to decode PNG icon: %w", err)
	}
	sizes := []int{16, 32, 48, 256}
	frames := make([]icoFrame, 0, len(sizes))
	for _, sz := range sizes {
		dst := resizeNRGBA(src, sz, sz)
		var buf bytes.Buffer
		if err := png.Encode(&buf, dst); err != nil {
			return nil, fmt.Errorf("failed to encode %dx%d PNG icon frame: %w", sz, sz, err)
		}
		wByte, hByte := byte(sz), byte(sz)
		if sz == 256 {
			wByte, hByte = 0, 0
		}
		frames = append(frames, icoFrame{
			width:    wByte,
			height:   hByte,
			planes:   1,
			bitCount: 32,
			data:     buf.Bytes(),
		})
	}
	return frames, nil
}

// resizeNRGBA produces clean anti-aliased thumbnails using premultiplied area averaging
// when downscaling and bilinear sampling when upscaling (zero external deps).
func resizeNRGBA(src image.Image, dstW, dstH int) *image.NRGBA {
	sb := src.Bounds()
	srcW := sb.Dx()
	srcH := sb.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	if srcW <= 0 || srcH <= 0 {
		return dst
	}

	// Preserve aspect ratio centered on a transparent square canvas
	scale := math.Min(float64(dstW)/float64(srcW), float64(dstH)/float64(srcH))
	drawW := int(math.Max(1, math.Round(float64(srcW)*scale)))
	drawH := int(math.Max(1, math.Round(float64(srcH)*scale)))
	offX := (dstW - drawW) / 2
	offY := (dstH - drawH) / 2

	// Copy source into compact NRGBA buffer once
	buf := image.NewNRGBA(image.Rect(0, 0, srcW, srcH))
	for y := 0; y < srcH; y++ {
		for x := 0; x < srcW; x++ {
			buf.Set(x, y, src.At(sb.Min.X+x, sb.Min.Y+y))
		}
	}

	scaleX := float64(srcW) / float64(drawW)
	scaleY := float64(srcH) / float64(drawH)

	for dy := 0; dy < drawH; dy++ {
		sy0 := float64(dy) * scaleY
		sy1 := float64(dy+1) * scaleY
		for dx := 0; dx < drawW; dx++ {
			sx0 := float64(dx) * scaleX
			sx1 := float64(dx+1) * scaleX

			if scaleX >= 1.0 && scaleY >= 1.0 {
				// Area average (premultiplied RGB to prevent dark alpha fringes)
				ix0 := int(math.Floor(sx0))
				iy0 := int(math.Floor(sy0))
				ix1 := int(math.Min(float64(srcW), math.Ceil(sx1)))
				iy1 := int(math.Min(float64(srcH), math.Ceil(sy1)))
				var sr, sg, sbSum, sa, totalW float64
				for sy := iy0; sy < iy1; sy++ {
					wy := math.Min(sy1, float64(sy+1)) - math.Max(sy0, float64(sy))
					if wy <= 0 {
						continue
					}
					for sx := ix0; sx < ix1; sx++ {
						wx := math.Min(sx1, float64(sx+1)) - math.Max(sx0, float64(sx))
						if wx <= 0 {
							continue
						}
						w := wx * wy
						c := buf.NRGBAAt(sx, sy)
						a := float64(c.A) / 255.0
						sr += float64(c.R) * a * w
						sg += float64(c.G) * a * w
						sbSum += float64(c.B) * a * w
						sa += a * w
						totalW += w
					}
				}
				if totalW > 0 && sa > 0 {
					aOut := sa / totalW
					dst.SetNRGBA(offX+dx, offY+dy, color.NRGBA{
						R: clampU8(sr / sa),
						G: clampU8(sg / sa),
						B: clampU8(sbSum / sa),
						A: clampU8(aOut * 255.0),
					})
				}
			} else {
				// Bilinear sample (premultiplied RGB)
				fx := (float64(dx)+0.5)*scaleX - 0.5
				fy := (float64(dy)+0.5)*scaleY - 0.5
				fx = math.Max(0, math.Min(float64(srcW-1), fx))
				fy = math.Max(0, math.Min(float64(srcH-1), fy))
				x0, y0 := int(fx), int(fy)
				x1, y1 := x0+1, y0+1
				if x1 >= srcW {
					x1 = srcW - 1
				}
				if y1 >= srcH {
					y1 = srcH - 1
				}
				tx, ty := fx-float64(x0), fy-float64(y0)
				weights := [4]float64{(1 - tx) * (1 - ty), tx * (1 - ty), (1 - tx) * ty, tx * ty}
				pts := [4]image.Point{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}}
				var sr, sg, sbSum, sa float64
				for k := 0; k < 4; k++ {
					c := buf.NRGBAAt(pts[k].X, pts[k].Y)
					a := float64(c.A) / 255.0
					w := weights[k]
					sr += float64(c.R) * a * w
					sg += float64(c.G) * a * w
					sbSum += float64(c.B) * a * w
					sa += a * w
				}
				if sa > 0 {
					dst.SetNRGBA(offX+dx, offY+dy, color.NRGBA{
						R: clampU8(sr / sa),
						G: clampU8(sg / sa),
						B: clampU8(sbSum / sa),
						A: clampU8(sa * 255.0),
					})
				}
			}
		}
	}
	return dst
}

func clampU8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func buildGroupIconPayload(frames []icoFrame) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0))            // idReserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))            // idType = 1 (icon)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(len(frames)))  // idCount
	for i, f := range frames {
		buf.WriteByte(f.width)
		buf.WriteByte(f.height)
		buf.WriteByte(f.colorCount)
		buf.WriteByte(f.reserved)
		_ = binary.Write(&buf, binary.LittleEndian, f.planes)
		_ = binary.Write(&buf, binary.LittleEndian, f.bitCount)
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(f.data)))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(i+1)) // RT_ICON ID (1-based)
	}
	return buf.Bytes()
}

// generateWindowsIconSyso writes a pure-Go COFF object (.syso) containing RT_ICON (3) and RT_GROUP_ICON (14)
// so Go's linker embeds the icon directly into the Windows PE .rsrc section (File Explorer, taskbar, shortcuts, title bar).
func generateWindowsIconSyso(iconPath, goarch string) ([]byte, error) {
	frames, err := loadIconFrames(iconPath)
	if err != nil {
		return nil, err
	}
	if len(frames) == 0 {
		return nil, fmt.Errorf("icon contains no image frames: %s", iconPath)
	}

	var machine uint16
	var relocType uint16
	switch strings.ToLower(strings.TrimSpace(goarch)) {
	case "amd64", "":
		machine = 0x8664   // IMAGE_FILE_MACHINE_AMD64
		relocType = 0x0003 // IMAGE_REL_AMD64_ADDR32NB
	case "arm64":
		machine = 0xAA64   // IMAGE_FILE_MACHINE_ARM64
		relocType = 0x0002 // IMAGE_REL_ARM64_ADDR32NB
	case "386":
		machine = 0x014C   // IMAGE_FILE_MACHINE_I386
		relocType = 0x0007 // IMAGE_REL_I386_DIR32NB
	default:
		return nil, fmt.Errorf("unsupported Windows GOARCH %q for icon embedding", goarch)
	}

	const (
		rtIcon      = 3
		rtGroupIcon = 14
		langID      = 0x0409 // en-US
	)

	groupPayload := buildGroupIconPayload(frames)
	nIcons := len(frames)

	// Calculate exact .rsrc layout (all directory headers and entries sorted strictly by ID ascending):
	// RootDir (16 + 2*8 = 32)
	// Type3Dir (RT_ICON): 16 + nIcons*8
	// Type14Dir (RT_GROUP_ICON): 16 + 1*8 = 24
	// LangDirs: (nIcons + 1) * (16 + 8) = (nIcons + 1) * 24
	// DataEntries: (nIcons + 1) * 16
	// Payloads: each 4-byte aligned
	rootDirOff := 0
	rootDirSz := 16 + 2*8

	type3DirOff := rootDirOff + rootDirSz
	type3DirSz := 16 + nIcons*8

	type14DirOff := type3DirOff + type3DirSz
	type14DirSz := 16 + 8

	langDirsOff := type14DirOff + type14DirSz
	langDirsSz := (nIcons + 1) * 24

	dataEntriesOff := langDirsOff + langDirsSz
	dataEntriesSz := (nIcons + 1) * 16

	payloadOff := dataEntriesOff + dataEntriesSz

	type payloadInfo struct {
		offset uint32
		size   uint32
		data   []byte
	}
	payloads := make([]payloadInfo, 0, nIcons+1)
	curOff := uint32(payloadOff)
	align4 := func(v uint32) uint32 { return (v + 3) &^ 3 }

	for _, f := range frames {
		curOff = align4(curOff)
		payloads = append(payloads, payloadInfo{offset: curOff, size: uint32(len(f.data)), data: f.data})
		curOff += uint32(len(f.data))
	}
	curOff = align4(curOff)
	payloads = append(payloads, payloadInfo{offset: curOff, size: uint32(len(groupPayload)), data: groupPayload})
	curOff += uint32(len(groupPayload))
	curOff = align4(curOff)

	rsrc := make([]byte, curOff)
	writeDir := func(off int, count uint16) {
		binary.LittleEndian.PutUint16(rsrc[off+14:off+16], count)
	}
	writeEntry := func(off int, id uint32, target uint32, isDir bool) {
		binary.LittleEndian.PutUint32(rsrc[off:off+4], id)
		val := target
		if isDir {
			val |= 0x80000000
		}
		binary.LittleEndian.PutUint32(rsrc[off+4:off+8], val)
	}

	// Root directory: RT_ICON (3) and RT_GROUP_ICON (14)
	writeDir(rootDirOff, 2)
	writeEntry(rootDirOff+16, rtIcon, uint32(type3DirOff), true)
	writeEntry(rootDirOff+24, rtGroupIcon, uint32(type14DirOff), true)

	// RT_ICON name/ID directory: IDs 1..nIcons
	writeDir(type3DirOff, uint16(nIcons))
	for i := 0; i < nIcons; i++ {
		lOff := langDirsOff + i*24
		writeEntry(type3DirOff+16+i*8, uint32(i+1), uint32(lOff), true)
		writeDir(lOff, 1)
		writeEntry(lOff+16, langID, uint32(dataEntriesOff+i*16), false)
	}

	// RT_GROUP_ICON name/ID directory: ID 1
	grpLangOff := langDirsOff + nIcons*24
	writeDir(type14DirOff, 1)
	writeEntry(type14DirOff+16, 1, uint32(grpLangOff), true)
	writeDir(grpLangOff, 1)
	writeEntry(grpLangOff+16, langID, uint32(dataEntriesOff+nIcons*16), false)

	// IMAGE_RESOURCE_DATA_ENTRY array + ADDR32NB relocation entries
	type coffReloc struct {
		virtualAddr uint32
		symbolIdx   uint32
		typ         uint16
	}
	relocs := make([]coffReloc, 0, len(payloads))
	for i, p := range payloads {
		deOff := dataEntriesOff + i*16
		binary.LittleEndian.PutUint32(rsrc[deOff:deOff+4], p.offset)
		binary.LittleEndian.PutUint32(rsrc[deOff+4:deOff+8], p.size)
		relocs = append(relocs, coffReloc{
			virtualAddr: uint32(deOff),
			symbolIdx:   0,
			typ:         relocType,
		})
		copy(rsrc[p.offset:p.offset+p.size], p.data)
	}

	// Assemble final COFF object file
	const (
		coffHdrSz = 20
		secHdrSz  = 40
		relocSz   = 10
		symSz     = 18
	)
	rawDataPtr := uint32(coffHdrSz + secHdrSz)
	relocPtr := rawDataPtr + uint32(len(rsrc))
	symTabPtr := relocPtr + uint32(len(relocs)*relocSz)

	var out bytes.Buffer
	// COFF File Header
	_ = binary.Write(&out, binary.LittleEndian, machine)
	_ = binary.Write(&out, binary.LittleEndian, uint16(1))         // NumberOfSections
	_ = binary.Write(&out, binary.LittleEndian, uint32(0))         // TimeDateStamp
	_ = binary.Write(&out, binary.LittleEndian, symTabPtr)         // PointerToSymbolTable
	_ = binary.Write(&out, binary.LittleEndian, uint32(1))         // NumberOfSymbols
	_ = binary.Write(&out, binary.LittleEndian, uint16(0))         // SizeOfOptionalHeader
	_ = binary.Write(&out, binary.LittleEndian, uint16(0))         // Characteristics

	// Section Header (.rsrc)
	var secName [8]byte
	copy(secName[:], ".rsrc")
	out.Write(secName[:])
	_ = binary.Write(&out, binary.LittleEndian, uint32(0))            // VirtualSize
	_ = binary.Write(&out, binary.LittleEndian, uint32(0))            // VirtualAddress
	_ = binary.Write(&out, binary.LittleEndian, uint32(len(rsrc)))    // SizeOfRawData
	_ = binary.Write(&out, binary.LittleEndian, rawDataPtr)           // PointerToRawData
	_ = binary.Write(&out, binary.LittleEndian, relocPtr)             // PointerToRelocations
	_ = binary.Write(&out, binary.LittleEndian, uint32(0))            // PointerToLineNumbers
	_ = binary.Write(&out, binary.LittleEndian, uint16(len(relocs)))  // NumberOfRelocations
	_ = binary.Write(&out, binary.LittleEndian, uint16(0))            // NumberOfLineNumbers
	_ = binary.Write(&out, binary.LittleEndian, uint32(0x40000040))   // INITIALIZED_DATA | MEM_READ

	// .rsrc raw data
	out.Write(rsrc)

	// Relocations
	for _, r := range relocs {
		_ = binary.Write(&out, binary.LittleEndian, r.virtualAddr)
		_ = binary.Write(&out, binary.LittleEndian, r.symbolIdx)
		_ = binary.Write(&out, binary.LittleEndian, r.typ)
	}

	// Symbol table (1 static symbol for .rsrc section)
	out.Write(secName[:])
	_ = binary.Write(&out, binary.LittleEndian, uint32(0)) // Value
	_ = binary.Write(&out, binary.LittleEndian, int16(1))  // SectionNumber (1-based)
	_ = binary.Write(&out, binary.LittleEndian, uint16(0)) // Type
	out.WriteByte(3)                                       // StorageClass = IMAGE_SYM_CLASS_STATIC
	out.WriteByte(0)                                       // NumberOfAuxSymbols

	// Empty COFF String Table (4-byte length field)
	_ = binary.Write(&out, binary.LittleEndian, uint32(4))

	return out.Bytes(), nil
}
