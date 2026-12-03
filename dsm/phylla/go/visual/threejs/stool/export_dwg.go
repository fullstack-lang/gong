package stool

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/cylinder"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

// dwgLayerSpec defines an AutoCAD layer name and ACI (AutoCAD Color Index).
type dwgLayerSpec struct {
	Name  string
	Color int16
}

// AutoCAD R11/R12 (AC1009) 16-byte section begin sentinels.
// Every corresponding END sentinel is the bitwise complement (^b) of its BEGIN sentinel.
var (
	dwgSentinelEntitiesBegin = [16]byte{0xC4, 0x6E, 0x68, 0x54, 0xF8, 0x6E, 0x33, 0x30, 0x63, 0x3E, 0xC1, 0x85, 0x2A, 0xDC, 0x94, 0x01}
	dwgSentinelBlockBegin    = [16]byte{0xDB, 0xEF, 0xB3, 0xF0, 0xC7, 0x3E, 0x6D, 0xA6, 0xC9, 0xB6, 0x24, 0x5C, 0x4C, 0x6F, 0x32, 0xCB}
	dwgSentinelLayerBegin    = [16]byte{0x0E, 0xC4, 0x64, 0x6F, 0xBB, 0x1D, 0xD3, 0x8B, 0x00, 0x49, 0xC2, 0xEF, 0x18, 0xEA, 0x6F, 0xFB}
	dwgSentinelStyleBegin    = [16]byte{0xE2, 0x3E, 0xC1, 0x82, 0x43, 0x9F, 0x61, 0x77, 0x50, 0xAB, 0xC7, 0x66, 0x96, 0x00, 0x06, 0x18}
	dwgSentinelLtypeBegin    = [16]byte{0xAC, 0x90, 0x1A, 0xCA, 0x1C, 0xBD, 0x95, 0x15, 0x16, 0x16, 0x4C, 0x14, 0xCE, 0x18, 0x88, 0xAF}
	dwgSentinelViewBegin     = [16]byte{0xC1, 0x3C, 0xAA, 0x56, 0x68, 0xF4, 0xB4, 0x1E, 0x4B, 0x74, 0xF4, 0x08, 0x42, 0x4D, 0xBF, 0xA5}
	dwgSentinelUCSBegin      = [16]byte{0x60, 0x4A, 0xFA, 0x3D, 0x84, 0x90, 0xCC, 0x5B, 0xEF, 0xE7, 0xD6, 0xA5, 0x7F, 0x1E, 0x61, 0xCD}
	dwgSentinelVportBegin    = [16]byte{0xF6, 0xED, 0x44, 0x61, 0x2A, 0xDC, 0xE4, 0x7B, 0x4E, 0xB9, 0x2B, 0xBB, 0x66, 0x60, 0x63, 0x8D}
	dwgSentinelAppidBegin    = [16]byte{0xE1, 0x25, 0xC2, 0x50, 0x36, 0x68, 0x6C, 0x0C, 0x3B, 0xD3, 0x5D, 0x56, 0xC1, 0x79, 0x1C, 0x3A}
	dwgSentinelDimstyleBegin = [16]byte{0xB4, 0x18, 0x3E, 0x42, 0xC9, 0x9F, 0xFF, 0xE5, 0xB6, 0xE2, 0xCB, 0xB3, 0x75, 0xC3, 0xC3, 0xB0}
	dwgSentinelVXBegin       = [16]byte{0xE0, 0xCA, 0x36, 0x7C, 0xCE, 0xE7, 0x58, 0x6F, 0x2B, 0x7D, 0x74, 0x55, 0x05, 0xF1, 0x44, 0x7F}
	dwgSentinelBlockEntBegin = [16]byte{0x72, 0x2B, 0x7D, 0xEC, 0x3E, 0x8C, 0x88, 0x6C, 0x7A, 0x72, 0x0A, 0xFD, 0xC8, 0x6C, 0x84, 0x26}
	dwgSentinelExtraEntBegin = [16]byte{0xD5, 0xF9, 0xD3, 0xBB, 0x0A, 0xA9, 0x69, 0xA6, 0xCD, 0x1C, 0x87, 0xC7, 0xEE, 0x80, 0x4B, 0x17}
	dwgSentinelAuxBegin      = [16]byte{0x29, 0x8D, 0xD1, 0x49, 0xA9, 0x73, 0x1F, 0xEA, 0x99, 0xDE, 0x32, 0xF9, 0x4D, 0x0A, 0xE0, 0x19}
)

const (
	dwgHeaderBytesBeforeCRC = 0x06BD
	dwgEntitiesStartOffset  = 0x06CF // 0x06BD + 2-byte CRC + 16-byte ENTITIES_BEGIN sentinel

	dwgEntityTypeSeqend   byte = 17
	dwgEntityTypePolyline byte = 19
	dwgEntityTypeVertex   byte = 20
	dwgEntityType3DFace   byte = 22

	dwgFlagR11HasAttribs byte   = 0x80
	dwgOptsPolylineFlag  uint16 = 0x0001
)

func dwgInvertSentinel(beg [16]byte) [16]byte {
	var end [16]byte
	for i, b := range beg {
		end[i] = ^b
	}
	return end
}

// dwgCRC16 computes the standard AutoCAD reflected CRC-16 (polynomial 0xA001, seed 0xC0C1).
func dwgCRC16(seed uint16, data []byte) uint16 {
	dx := seed
	for _, b := range data {
		c := uint16(b ^ byte(dx&0xff))
		for range 8 {
			if c&1 != 0 {
				c = (c >> 1) ^ 0xA001
			} else {
				c >>= 1
			}
		}
		dx = ((dx >> 8) & 0xff) ^ c
	}
	return dx
}

func putU16(buf []byte, off int, v uint16) {
	binary.LittleEndian.PutUint16(buf[off:off+2], v)
}

func putU32(buf []byte, off int, v uint32) {
	binary.LittleEndian.PutUint32(buf[off:off+4], v)
}

func putF64(buf []byte, off int, v float64) {
	binary.LittleEndian.PutUint64(buf[off:off+8], math.Float64bits(v))
}

func putFixedName(buf []byte, off, maxLen int, s string) {
	n := len(s)
	if n > maxLen-1 {
		n = maxLen - 1
	}
	copy(buf[off:off+n], s[:n])
}

type dwgBounds3D struct {
	minX, minY, minZ float64
	maxX, maxY, maxZ float64
	valid            bool
}

func (b *dwgBounds3D) include(x, y, z float64) {
	if !b.valid {
		b.minX, b.maxX = x, x
		b.minY, b.maxY = y, y
		b.minZ, b.maxZ = z, z
		b.valid = true
		return
	}
	if x < b.minX {
		b.minX = x
	}
	if x > b.maxX {
		b.maxX = x
	}
	if y < b.minY {
		b.minY = y
	}
	if y > b.maxY {
		b.maxY = y
	}
	if z < b.minZ {
		b.minZ = z
	}
	if z > b.maxZ {
		b.maxZ = z
	}
}

func buildLayerRecordR11(flag byte, name string, colorACI int16) []byte {
	rec := make([]byte, 41)
	rec[0] = flag
	putFixedName(rec, 1, 32, name)
	putU16(rec, 33, 0xFFFF) // used = -1
	putU16(rec, 35, uint16(colorACI))
	putU16(rec, 37, 0) // ltype index 0 = CONTINUOUS
	putU16(rec, 39, dwgCRC16(0xC0C1, rec[:39]))
	return rec
}

func buildStyleRecordR11() []byte {
	rec := make([]byte, 198)
	rec[0] = 0
	putFixedName(rec, 1, 32, "STANDARD")
	putU16(rec, 33, 0xFFFF)
	putF64(rec, 35, 0.0) // text_size
	putF64(rec, 43, 1.0) // width_factor
	putF64(rec, 51, 0.0) // oblique_angle
	rec[59] = 0          // generation
	putF64(rec, 60, 2.5) // last_height (mm)
	putFixedName(rec, 68, 64, "txt")
	putU16(rec, 196, dwgCRC16(0xC0C1, rec[:196]))
	return rec
}

func buildLtypeRecordR11() []byte {
	rec := make([]byte, 191)
	rec[0] = 0x40
	putFixedName(rec, 1, 32, "CONTINUOUS")
	putU16(rec, 33, 0xFFFF)
	putFixedName(rec, 35, 48, "Solid line")
	rec[83] = 'A'
	rec[84] = 0
	putU16(rec, 189, dwgCRC16(0xC0C1, rec[:189]))
	return rec
}

func buildAppidRecordR11() []byte {
	rec := make([]byte, 37)
	rec[0] = 0
	putFixedName(rec, 1, 32, "ACAD")
	putU16(rec, 33, 0xFFFF)
	putU16(rec, 35, dwgCRC16(0xC0C1, rec[:35]))
	return rec
}

func buildVportRecordR11(viewCtrX, viewCtrY, viewSize float64, is3D bool) []byte {
	rec := make([]byte, 253)
	rec[0] = 0x80
	putFixedName(rec, 1, 32, "*ACTIVE")
	putU16(rec, 33, 0xFFFF)
	// lower_left (0,0), upper_right (1,1)
	putF64(rec, 35, 0.0)
	putF64(rec, 43, 0.0)
	putF64(rec, 51, 1.0)
	putF64(rec, 59, 1.0)
	// view_target (0, 0, 0)
	putF64(rec, 67, 0.0)
	putF64(rec, 75, 0.0)
	putF64(rec, 83, 0.0)
	// VIEWDIR
	if is3D {
		putF64(rec, 91, 1.0)
		putF64(rec, 99, -1.0)
		putF64(rec, 107, 0.75)
	} else {
		putF64(rec, 91, 0.0)
		putF64(rec, 99, 0.0)
		putF64(rec, 107, 1.0)
	}
	putF64(rec, 115, 0.0)      // VIEWTWIST
	putF64(rec, 123, viewSize) // VIEWSIZE
	putF64(rec, 131, viewCtrX) // VIEWCTR.x
	putF64(rec, 139, viewCtrY) // VIEWCTR.y
	putF64(rec, 147, 1.38)     // aspect_ratio
	putF64(rec, 155, 50.0)     // LENSLENGTH
	putF64(rec, 163, 0.0)      // FRONTZ
	putF64(rec, 171, 0.0)      // BACKZ
	putU16(rec, 179, 0)        // UCSFOLLOW
	putU16(rec, 181, 100)      // circle_zoom
	putU16(rec, 183, 1)        // FASTZOOM
	putU16(rec, 185, 1)        // UCSICON
	putU16(rec, 187, 0)        // SNAPMODE
	putU16(rec, 189, 0)        // GRIDMODE
	putU16(rec, 191, 0)        // SNAPSTYLE
	putU16(rec, 193, 0)        // SNAPISOPAIR
	putF64(rec, 195, 0.0)      // SNAPANG
	putF64(rec, 203, 0.0)      // SNAPBASE.x
	putF64(rec, 211, 0.0)      // SNAPBASE.y
	putF64(rec, 219, 10.0)     // SNAPUNIT.x
	putF64(rec, 227, 10.0)     // SNAPUNIT.y
	putF64(rec, 235, 10.0)     // GRIDUNIT.x
	putF64(rec, 243, 10.0)     // GRIDUNIT.y
	putU16(rec, 251, dwgCRC16(0xC0C1, rec[:251]))
	return rec
}

// writeDWGClosedPolylineZ0 appends a closed 2D POLYLINE + VERTEX_2D* + SEQEND at Z=0
// in right-handed CAD XY coordinates (mapping Three.js (X, Z) -> CAD (X, -Z)).
func writeDWGClosedPolylineZ0(entBuf *bytes.Buffer, layerIdx uint16, pts []pt2D, bounds *dwgBounds3D) {
	if len(pts) < 3 {
		return
	}
	plineFileOffset := uint32(dwgEntitiesStartOffset + entBuf.Len())

	// 1. POLYLINE_2D header entity (11 bytes)
	var pline [11]byte
	pline[0] = dwgEntityTypePolyline
	pline[1] = dwgFlagR11HasAttribs
	putU16(pline[:], 2, 11)
	putU16(pline[:], 4, layerIdx)
	putU16(pline[:], 6, dwgOptsPolylineFlag)
	pline[8] = 0x01 // flag 1 = closed 2D polyline
	putU16(pline[:], 9, dwgCRC16(0xC0C1, pline[:9]))
	entBuf.Write(pline[:])

	// 2. VERTEX_2D entities (26 bytes each at Z=0)
	var vert [26]byte
	vert[0] = dwgEntityTypeVertex
	vert[1] = 0x00
	putU16(vert[:], 2, 26)
	putU16(vert[:], 4, layerIdx)
	putU16(vert[:], 6, 0x0000)
	for _, p := range pts {
		cadX, cadY := p.X, -p.Z
		bounds.include(cadX, cadY, 0.0)
		putF64(vert[:], 8, cadX)
		putF64(vert[:], 16, cadY)
		putU16(vert[:], 24, dwgCRC16(0xC0C1, vert[:24]))
		entBuf.Write(vert[:])
	}

	// 3. SEQEND entity (14 bytes, storing absolute file offset of parent POLYLINE)
	var seqend [14]byte
	seqend[0] = dwgEntityTypeSeqend
	seqend[1] = 0x00
	putU16(seqend[:], 2, 14)
	putU16(seqend[:], 4, layerIdx)
	putU16(seqend[:], 6, 0x0000)
	putU32(seqend[:], 8, plineFileOffset)
	putU16(seqend[:], 12, dwgCRC16(0xC0C1, seqend[:12]))
	entBuf.Write(seqend[:])
}

// writeDWGGeom3DFaces appends 3DFACE entities (106 bytes per triangle) in Z-up CAD coordinates.
func writeDWGGeom3DFaces(entBuf *bytes.Buffer, layerIdx uint16, geom *threejs.BufferGeometry, bounds *dwgBounds3D) {
	if geom == nil || len(geom.Vertices) == 0 || len(geom.Faces) == 0 {
		return
	}
	toCAD := func(v *threejs.Vector3) (float64, float64, float64) {
		return v.X, -v.Z, v.Y
	}

	var face [106]byte
	face[0] = dwgEntityType3DFace
	face[1] = 0x00
	putU16(face[:], 2, 106)
	putU16(face[:], 4, layerIdx)
	putU16(face[:], 6, 0x0000)

	for _, f := range geom.Faces {
		if f.V1 >= len(geom.Vertices) || f.V2 >= len(geom.Vertices) || f.V3 >= len(geom.Vertices) {
			continue
		}
		x1, y1, z1 := toCAD(geom.Vertices[f.V1])
		x2, y2, z2 := toCAD(geom.Vertices[f.V2])
		x3, y3, z3 := toCAD(geom.Vertices[f.V3])
		bounds.include(x1, y1, z1)
		bounds.include(x2, y2, z2)
		bounds.include(x3, y3, z3)

		putF64(face[:], 8, x1)
		putF64(face[:], 16, y1)
		putF64(face[:], 24, z1)
		putF64(face[:], 32, x2)
		putF64(face[:], 40, y2)
		putF64(face[:], 48, z2)
		putF64(face[:], 56, x3)
		putF64(face[:], 64, y3)
		putF64(face[:], 72, z3)
		// Repeat 3rd vertex as 4th corner per AutoCAD 3DFACE triangle convention.
		putF64(face[:], 80, x3)
		putF64(face[:], 88, y3)
		putF64(face[:], 96, z3)
		putU16(face[:], 104, dwgCRC16(0xC0C1, face[:104]))
		entBuf.Write(face[:])
	}
}

type dwgTableDescriptor struct {
	auxID     uint16
	hdrOffset int
	recSize   uint16
	recCount  uint16
	begSent   [16]byte
	records   []byte
	dataAddr  uint32
}

// assembleAC1009DWG builds a complete binary AutoCAD R12 (AC1009) .dwg file with Layer "0"
// followed by customLayers, all required symbol tables, section sentinels, AuxHeader, and CRCs.
func assembleAC1009DWG(customLayers []dwgLayerSpec, entities []byte, bounds dwgBounds3D, is3D bool) []byte {
	if !bounds.valid {
		bounds.minX, bounds.minY, bounds.minZ = -300, -300, 0
		bounds.maxX, bounds.maxY, bounds.maxZ = 300, 300, 450
	}
	cx := 0.5 * (bounds.minX + bounds.maxX)
	cy := 0.5 * (bounds.minY + bounds.maxY)
	spanXY := math.Max(bounds.maxX-bounds.minX, bounds.maxY-bounds.minY)
	viewSize := math.Max(spanXY*1.25, 50.0)

	// Layer 0 ("0", ACI 7) is mandatory at index 0 in AutoCAD DWG files; custom layers follow at 1..N.
	var layerRecords bytes.Buffer
	layerRecords.Write(buildLayerRecordR11(0x00, "0", 7))
	for _, l := range customLayers {
		layerRecords.Write(buildLayerRecordR11(0x00, l.Name, l.Color))
	}
	totalLayers := uint16(1 + len(customLayers))

	tables := []dwgTableDescriptor{
		{auxID: 1, hdrOffset: 0x002C, recSize: 45, recCount: 0, begSent: dwgSentinelBlockBegin},
		{auxID: 2, hdrOffset: 0x0036, recSize: 41, recCount: totalLayers, begSent: dwgSentinelLayerBegin, records: layerRecords.Bytes()},
		{auxID: 3, hdrOffset: 0x0040, recSize: 198, recCount: 1, begSent: dwgSentinelStyleBegin, records: buildStyleRecordR11()},
		{auxID: 5, hdrOffset: 0x004A, recSize: 191, recCount: 1, begSent: dwgSentinelLtypeBegin, records: buildLtypeRecordR11()},
		{auxID: 6, hdrOffset: 0x0054, recSize: 153, recCount: 0, begSent: dwgSentinelViewBegin},
		{auxID: 7, hdrOffset: 0x03EF, recSize: 109, recCount: 0, begSent: dwgSentinelUCSBegin},
		{auxID: 8, hdrOffset: 0x0500, recSize: 253, recCount: 1, begSent: dwgSentinelVportBegin, records: buildVportRecordR11(cx, cy, viewSize, is3D)},
		{auxID: 9, hdrOffset: 0x0512, recSize: 37, recCount: 1, begSent: dwgSentinelAppidBegin, records: buildAppidRecordR11()},
		{auxID: 10, hdrOffset: 0x0522, recSize: 324, recCount: 0, begSent: dwgSentinelDimstyleBegin},
		{auxID: 11, hdrOffset: 0x069F, recSize: 43, recCount: 0, begSent: dwgSentinelVXBegin},
	}

	entitiesStart := uint32(dwgEntitiesStartOffset)
	entitiesEnd := entitiesStart + uint32(len(entities))

	// Compute exact byte offsets of all 10 symbol tables, block entities, extra entities, and auxheader.
	cursor := entitiesEnd + 16 // after ENTITIES_END sentinel
	for i := range tables {
		cursor += 16 // <TABLE>_BEGIN sentinel
		tables[i].dataAddr = cursor
		cursor += uint32(len(tables[i].records))
		cursor += 16 // <TABLE>_END sentinel
	}

	blocksStart := cursor + 16 // after BLOCK_ENTITIES_BEGIN sentinel
	cursor = blocksStart + 16  // 0 bytes + BLOCK_ENTITIES_END sentinel

	extrasStart := cursor + 16 // after EXTRA_ENTITIES_BEGIN sentinel
	cursor = extrasStart + 16  // 0 bytes + EXTRA_ENTITIES_END sentinel

	auxHeaderSentinelAddr := cursor

	// Build 1725-byte (0x06BD) AC1009 file header + 205 R11/R12 header variables.
	hdr := make([]byte, dwgHeaderBytesBeforeCRC)
	copy(hdr[0:6], "AC1009")
	hdr[0x000B] = 0                    // maint_rel_version
	hdr[0x000C] = 1                    // zero_one_or_three
	putU16(hdr, 0x000D, 3)             // numentity_sections = 3
	putU16(hdr, 0x000F, 5)             // sections = 5
	putU16(hdr, 0x0011, 205)           // numheader_vars = 205 (R11/R12)
	hdr[0x0013] = 0                    // dwg_version
	putU32(hdr, 0x0014, entitiesStart) // entities_start
	putU32(hdr, 0x0018, entitiesEnd)   // entities_end
	putU32(hdr, 0x001C, blocksStart)   // blocks_start
	putU32(hdr, 0x0020, 0x40000000)    // blocks_size (flag 0x40000000 | 0)
	putU32(hdr, 0x0024, extrasStart)   // extras_start
	putU32(hdr, 0x0028, 0x80000000)    // extras_size (flag 0x80000000 | 0)

	// Drawing extents, limits, and active view in millimeters.
	putF64(hdr, 0x0078, bounds.minX) // EXTMIN
	putF64(hdr, 0x0080, bounds.minY)
	putF64(hdr, 0x0088, bounds.minZ)
	putF64(hdr, 0x0090, bounds.maxX) // EXTMAX
	putF64(hdr, 0x0098, bounds.maxY)
	putF64(hdr, 0x00A0, bounds.maxZ)
	putF64(hdr, 0x00A8, bounds.minX-50.0) // LIMMIN
	putF64(hdr, 0x00B0, bounds.minY-50.0)
	putF64(hdr, 0x00B8, bounds.maxX+50.0) // LIMMAX
	putF64(hdr, 0x00C0, bounds.maxY+50.0)
	putF64(hdr, 0x00C8, cx)       // VIEWCTR.x
	putF64(hdr, 0x00D0, cy)       // VIEWCTR.y
	putF64(hdr, 0x00D8, 0.0)      // VIEWCTR.z
	putF64(hdr, 0x00E0, viewSize) // VIEWSIZE

	// Standard AutoCAD R12 metric drawing defaults.
	putF64(hdr, 0x00EA, 1.0) // SNAPUNIT.x
	putF64(hdr, 0x00F2, 1.0) // SNAPUNIT.y
	putU16(hdr, 0x012A, 1)   // REGENMODE
	putU16(hdr, 0x012C, 1)   // FILLMODE
	putU16(hdr, 0x0130, 2)   // DRAGMODE
	putF64(hdr, 0x0132, 1.0) // LTSCALE
	putF64(hdr, 0x013A, 2.5) // TEXTSIZE
	putF64(hdr, 0x0142, 0.2) // TRACEWID
	putU16(hdr, 0x014A, 0)   // CLAYER = 0 ("0")
	putU32(hdr, 0x014C, 15)  // oldCECOLOR_lo
	putF64(hdr, 0x015C, 1.380722891566265)
	putU16(hdr, 0x0164, 2)   // LUNITS = 2 (Decimal)
	putU16(hdr, 0x0166, 4)   // LUPREC = 4
	putF64(hdr, 0x017A, 0.1) // SKETCHINC
	putU16(hdr, 0x0192, 1)   // ATTMODE
	putFixedName(hdr, 0x0194, 15, "acad")
	putF64(hdr, 0x01A3, 1.0)    // DIMSCALE
	putF64(hdr, 0x01AB, 2.5)    // DIMASZ
	putF64(hdr, 0x01B3, 0.625)  // DIMEXO
	putF64(hdr, 0x01BB, 3.75)   // DIMDLI
	putF64(hdr, 0x01C3, 1.25)   // DIMEXE
	putF64(hdr, 0x01DB, 2.5)    // DIMTXT
	putF64(hdr, 0x01E3, 2.5)    // DIMCEN
	hdr[0x01F5] = 1             // DIMTIH
	hdr[0x01F6] = 1             // DIMTOH
	putF64(hdr, 0x0249, 1.0)    // VIEWDIR.z = 1.0
	putU16(hdr, 0x02E3, 1)      // BLIPMODE
	putU16(hdr, 0x0317, 100)    // circle_zoom
	putU16(hdr, 0x031B, 256)    // CECOLOR = BYLAYER (256)
	putU16(hdr, 0x031D, 0x7FFF) // CELTYPE = BYLAYER
	putU32(hdr, 0x031F, 2461377)
	putU32(hdr, 0x0327, 2461377)
	putU16(hdr, 0x033F, 1)    // USRTIMER
	putU16(hdr, 0x0341, 1)    // FASTZOOM
	hdr[0x03A2] = 2           // DIMALTD
	hdr[0x03A3] = 1           // DIMASO
	hdr[0x03A4] = 1           // DIMSHO
	putF64(hdr, 0x03C5, 25.4) // DIMALTF
	putF64(hdr, 0x03CD, 1.0)  // DIMLFAC
	putU16(hdr, 0x03D5, 8)    // SPLINESEGS
	putU16(hdr, 0x03D9, 1)    // ATTREQ
	putU16(hdr, 0x03ED, 1)    // MIRRTEXT
	putF64(hdr, 0x0413, 1.0)  // UCSXDIR.x = 1.0
	putF64(hdr, 0x0433, 1.0)  // UCSYDIR.y = 1.0
	putF64(hdr, 0x045B, 50.0) // LENSLENGTH
	putU16(hdr, 0x04F6, 6)    // SURFU
	putU16(hdr, 0x04F8, 6)    // SURFV
	putU16(hdr, 0x04FA, 6)    // SURFTYPE
	putU16(hdr, 0x04FC, 6)    // SURFTAB1
	putU16(hdr, 0x04FE, 6)    // SURFTAB2
	putU16(hdr, 0x050C, 6)    // SPLINETYPE
	putU16(hdr, 0x050E, 1)    // UCSICON
	putU16(hdr, 0x0510, 0xFFFF)
	putU16(hdr, 0x051C, 1) // WORLDVIEW
	putU16(hdr, 0x051E, 5)
	putU16(hdr, 0x0520, 1)
	putU16(hdr, 0x052C, 0xFFFF)
	putU16(hdr, 0x0537, 3)    // SHADEDGE
	putU16(hdr, 0x0539, 70)   // SHADEDIF
	putF64(hdr, 0x053F, 1.0)  // unit1_ratio
	putF64(hdr, 0x0547, 1.0)  // unit2_ratio
	putF64(hdr, 0x054F, 1.0)  // unit3_ratio
	putF64(hdr, 0x0557, 1.0)  // unit4_ratio
	putFixedName(hdr, 0x055F, 32, "mm")
	putF64(hdr, 0x05DF, 1.0)    // DIMTFAC
	putF64(hdr, 0x05FF, 1.0)    // PUCSXDIR.x
	putF64(hdr, 0x061F, 1.0)    // PUCSYDIR.y
	putU16(hdr, 0x062F, 0xFFFF) // PUCSNAME
	putU16(hdr, 0x0631, 1)      // TILEMODE = 1 (Model Space)
	putF64(hdr, 0x0637, 1e20)   // PEXTMIN
	putF64(hdr, 0x063F, 1e20)
	putF64(hdr, 0x0647, 1e20)
	putF64(hdr, 0x064F, -1e20) // PEXTMAX
	putF64(hdr, 0x0657, -1e20)
	putF64(hdr, 0x065F, -1e20)
	putF64(hdr, 0x0677, 420.0) // PLIMMAX (A3 mm)
	putF64(hdr, 0x067F, 297.0)
	putU16(hdr, 0x06A9, 16)  // MAXACTVP
	putF64(hdr, 0x06AB, 0.9) // DIMGAP

	// Patch all 10 table headers inside hdr (5 at 0x002C..0x005D, 5 interleaved in R11 header vars).
	for _, t := range tables {
		putU16(hdr, t.hdrOffset, t.recSize)
		putU16(hdr, t.hdrOffset+2, t.recCount)
		putU16(hdr, t.hdrOffset+4, 0)
		putU32(hdr, t.hdrOffset+6, t.dataAddr)
	}

	var out bytes.Buffer
	out.Grow(int(auxHeaderSentinelAddr) + 200)

	// 1. Header + Header CRC-16
	out.Write(hdr)
	var crcBytes [2]byte
	putU16(crcBytes[:], 0, dwgCRC16(0xC0C1, hdr))
	out.Write(crcBytes[:])

	// 2. Entities section
	out.Write(dwgSentinelEntitiesBegin[:])
	out.Write(entities)
	entEnd := dwgInvertSentinel(dwgSentinelEntitiesBegin)
	out.Write(entEnd[:])

	// 3. All 10 symbol table sections
	for _, t := range tables {
		out.Write(t.begSent[:])
		out.Write(t.records)
		endSent := dwgInvertSentinel(t.begSent)
		out.Write(endSent[:])
	}

	// 4. Block entities & Extra entities sections (empty)
	out.Write(dwgSentinelBlockEntBegin[:])
	blkEntEnd := dwgInvertSentinel(dwgSentinelBlockEntBegin)
	out.Write(blkEntEnd[:])

	out.Write(dwgSentinelExtraEntBegin[:])
	extEntEnd := dwgInvertSentinel(dwgSentinelExtraEntBegin)
	out.Write(extEntEnd[:])

	// 5. R11/R12 AuxHeader section (sentinel + 136-byte payload + 2-byte CRC + end sentinel)
	out.Write(dwgSentinelAuxBegin[:])
	aux := make([]byte, 136)
	putU16(aux, 0, 16)                    // num_auxheader_variables = 16
	putU16(aux, 2, 138)                   // auxheader_size = 138 (136 + 2 CRC)
	putU32(aux, 4, entitiesStart)         // entities_start
	putU32(aux, 8, entitiesEnd)           // entities_end
	putU32(aux, 12, blocksStart)          // blocks_start
	putU32(aux, 16, extrasStart)          // extras_start
	putU16(aux, 20, 0)                    // R11_HANDLING = 0
	putU16(aux, 30, uint16(len(tables)))  // num_aux_tables = 10
	for i, t := range tables {
		off := 32 + i*10
		putU16(aux, off, t.auxID)
		putU16(aux, off+2, t.recSize)
		putU16(aux, off+4, t.recCount)
		putU32(aux, off+6, t.dataAddr)
	}
	putU32(aux, 132, auxHeaderSentinelAddr)
	out.Write(aux)
	putU16(crcBytes[:], 0, dwgCRC16(0xC0C1, aux))
	out.Write(crcBytes[:])
	auxEnd := dwgInvertSentinel(dwgSentinelAuxBegin)
	out.Write(auxEnd[:])

	return out.Bytes()
}

// GenerateStool2DDWG exports the four planar contour sets projected onto Z=0 in native binary
// AutoCAD DWG (AC1009 / R12) format for CNC/CAD fabrication:
//   - SEAT_TOP    (layer 1, blue ACI 5):    closed outer contour of the seat top
//   - SEAT_BOTTOM (layer 2, green ACI 3):   closed outer contour of the seat bottom
//   - FEET_TOP    (layer 3, red ACI 1):     radial array of closed foot top contours
//   - FEET_BOTTOM (layer 4, magenta ACI 6): radial array of closed foot bottom contours
func GenerateStool2DDWG(stager *models.Stager, plant *models.PlantAbstract) []byte {
	if plant == nil || plant.PlantType != models.Stool || plant.StoolAbstract == nil {
		return nil
	}

	stage := threejs.NewStage("export_2d_dwg")
	params := cylinder.Cylinder3DParams{
		NamePrefix:            "Stool",
		CanvasName:            "Stool 3D Canvas",
		RadialRepetitions:     plant.StoolAbstract.RadialRepetitions,
		Transparency:          plant.StoolAbstract.Transparency,
		RelativeTubeDiameter:  plant.StoolAbstract.RelativeTubeDiameter,
		RelativeHeight3DTorus: plant.StoolAbstract.RelativeHeight3DTorus,
		VerticalScale:         plant.StoolAbstract.StoolTorusVerticalScale,
		RelativeHeight:        plant.StoolAbstract.RelativeHeight,
		ProjectionAngle:       plant.StoolAbstract.ProjectionAngle,
		HasRotatedShapes:      true,
	}

	base := cylinder.RenderCylinder3DBase(stage, stager, plant, params)
	if base == nil || base.ResampledBaseCurve == nil || plant.StartArcShapeGrid == nil || len(plant.StartArcShapeGrid.StartArcShapes) == 0 {
		return nil
	}

	layers := []dwgLayerSpec{
		{Name: "SEAT_TOP", Color: 5},    // layer index 1: blue
		{Name: "SEAT_BOTTOM", Color: 3}, // layer index 2: green
		{Name: "FEET_TOP", Color: 1},    // layer index 3: red
		{Name: "FEET_BOTTOM", Color: 6}, // layer index 4: magenta
	}

	var entBuf bytes.Buffer
	var bounds dwgBounds3D

	if plant.StoolAbstract.IsGrasshopperMode {
		ghRes := computeGrasshopperContours(
			stage,
			plant,
			base.ResampledBaseCurve,
			base.RadialRepetitions,
			base.GlobalR,
			base.TopHeight,
			base.TorusHeight,
			base.GrowthVectorX,
			base.GrowthVectorY,
			base.ProjAngleRad,
			base.ExpectedDegrees,
		)
		if ghRes == nil {
			return nil
		}

		writeDWGClosedPolylineZ0(&entBuf, 1, ghRes.SeatTopRing, &bounds)
		writeDWGClosedPolylineZ0(&entBuf, 2, ghRes.SeatBottomRing, &bounds)

		rotateLoop := func(loop []pt2D, rot float64) []pt2D {
			c, s := math.Cos(rot), math.Sin(rot)
			out := make([]pt2D, len(loop))
			for i, p := range loop {
				out[i] = pt2D{X: p.X*c - p.Z*s, Z: p.X*s + p.Z*c}
			}
			return out
		}

		if ghRes.LegTopContour != nil {
			for k := range ghRes.RadialReps {
				rot := float64(k) * 2.0 * math.Pi / float64(ghRes.RadialReps)
				writeDWGClosedPolylineZ0(&entBuf, 3, rotateLoop(ghRes.LegTopContour.Loop, rot), &bounds)
			}
		}
		if ghRes.LegBotContour != nil {
			for k := range ghRes.RadialReps {
				rot := float64(k) * 2.0 * math.Pi / float64(ghRes.RadialReps)
				writeDWGClosedPolylineZ0(&entBuf, 4, rotateLoop(ghRes.LegBotContour.Loop, rot), &bounds)
			}
		}
	} else {
		vecsTo2D := func(vecs []*threejs.Vector3) []pt2D {
			out := make([]pt2D, len(vecs))
			for i, v := range vecs {
				out[i] = pt2D{X: v.X, Z: v.Z}
			}
			return out
		}
		legacy := computeLegacyStoolCurves(stage, plant, base)
		if legacy == nil {
			return nil
		}
		writeDWGClosedPolylineZ0(&entBuf, 1, vecsTo2D(base.RotTopPoints), &bounds)
		writeDWGClosedPolylineZ0(&entBuf, 2, vecsTo2D(legacy.rotSeatBottomPoints), &bounds)
		for k := range base.RadialRepetitions {
			rot := float64(k) * 2.0 * math.Pi / float64(base.RadialRepetitions)
			c, s := math.Cos(rot), math.Sin(rot)
			topLoop := make([]pt2D, len(legacy.projSeatBottomEyePoints))
			botLoop := make([]pt2D, len(legacy.projStoolBottomEyePoints))
			for i, p := range legacy.projSeatBottomEyePoints {
				topLoop[i] = pt2D{X: p.X*c - p.Z*s, Z: p.X*s + p.Z*c}
			}
			for i, p := range legacy.projStoolBottomEyePoints {
				botLoop[i] = pt2D{X: p.X*c - p.Z*s, Z: p.X*s + p.Z*c}
			}
			writeDWGClosedPolylineZ0(&entBuf, 3, topLoop, &bounds)
			writeDWGClosedPolylineZ0(&entBuf, 4, botLoop, &bounds)
		}
	}

	return assembleAC1009DWG(layers, entBuf.Bytes(), bounds, false)
}

// GenerateStool3DDWG exports the 3D stool seat and legs meshes as native binary AutoCAD DWG
// (AC1009 / R12) 3DFACE entities on layers STOOL_SEAT and STOOL_LEGS in Z-up CAD coordinates.
func GenerateStool3DDWG(stager *models.Stager, plant *models.PlantAbstract) []byte {
	if plant == nil || plant.PlantType != models.Stool || plant.StoolAbstract == nil {
		return nil
	}

	stage := threejs.NewStage("export_3d_dwg")
	res := ComputeStoolGeometries(stage, stager, plant)
	if res == nil {
		return nil
	}

	layers := []dwgLayerSpec{
		{Name: "STOOL_SEAT", Color: 40}, // layer index 1
		{Name: "STOOL_LEGS", Color: 30}, // layer index 2
	}

	var entBuf bytes.Buffer
	var bounds dwgBounds3D
	writeDWGGeom3DFaces(&entBuf, 1, res.SeatGeom, &bounds)
	writeDWGGeom3DFaces(&entBuf, 2, res.LegsGeom, &bounds)

	return assembleAC1009DWG(layers, entBuf.Bytes(), bounds, true)
}
