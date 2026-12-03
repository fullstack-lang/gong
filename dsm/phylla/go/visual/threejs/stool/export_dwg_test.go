package stool

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

type parsedAC1009Summary struct {
	layers        map[string]bool
	polylineCount int
	vertexCount   int
	seqendCount   int
	face3DCount   int
}

// verifyAndParseAC1009DWG validates every section, sentinel, table pointer, record CRC-16,
// entity CRC-16, POLYLINE->VERTEX->SEQEND chain, 3DFACE finite coordinate, and AuxHeader
// of a binary AutoCAD R11/R12 (AC1009) .dwg byte buffer.
func verifyAndParseAC1009DWG(t *testing.T, label string, data []byte) parsedAC1009Summary {
	t.Helper()
	if len(data) < dwgEntitiesStartOffset+200 {
		t.Fatalf("%s: DWG too small (%d bytes)", label, len(data))
	}
	if string(data[:6]) != "AC1009" {
		t.Fatalf("%s: expected magic AC1009, got %q", label, string(data[:6]))
	}

	numHdrVars := binary.LittleEndian.Uint16(data[0x0011:0x0013])
	if numHdrVars != 205 {
		t.Fatalf("%s: expected numheader_vars=205, got %d", label, numHdrVars)
	}

	// 1. Header CRC-16 check
	hdrCRCStored := binary.LittleEndian.Uint16(data[dwgHeaderBytesBeforeCRC : dwgHeaderBytesBeforeCRC+2])
	hdrCRCCalc := dwgCRC16(0xC0C1, data[:dwgHeaderBytesBeforeCRC])
	if hdrCRCStored != hdrCRCCalc {
		t.Fatalf("%s: header CRC mismatch stored=0x%04X calc=0x%04X", label, hdrCRCStored, hdrCRCCalc)
	}

	entStart := int(binary.LittleEndian.Uint32(data[0x0014:0x0018]))
	entEnd := int(binary.LittleEndian.Uint32(data[0x0018:0x001C]))
	blkStart := int(binary.LittleEndian.Uint32(data[0x001C:0x0020]))
	extStart := int(binary.LittleEndian.Uint32(data[0x0024:0x0028]))

	if entStart != dwgEntitiesStartOffset {
		t.Fatalf("%s: expected entities_start=0x%X, got 0x%X", label, dwgEntitiesStartOffset, entStart)
	}
	if !bytes.Equal(data[entStart-16:entStart], dwgSentinelEntitiesBegin[:]) {
		t.Fatalf("%s: missing ENTITIES_BEGIN sentinel", label)
	}
	entEndSentinel := dwgInvertSentinel(dwgSentinelEntitiesBegin)
	if !bytes.Equal(data[entEnd:entEnd+16], entEndSentinel[:]) {
		t.Fatalf("%s: missing ENTITIES_END sentinel at 0x%X", label, entEnd)
	}

	// 2. Verify all 10 symbol tables & their per-record CRC-16s
	tableChecks := []struct {
		name      string
		hdrOffset int
		begSent   [16]byte
	}{
		{"BLOCK", 0x002C, dwgSentinelBlockBegin},
		{"LAYER", 0x0036, dwgSentinelLayerBegin},
		{"STYLE", 0x0040, dwgSentinelStyleBegin},
		{"LTYPE", 0x004A, dwgSentinelLtypeBegin},
		{"VIEW", 0x0054, dwgSentinelViewBegin},
		{"UCS", 0x03EF, dwgSentinelUCSBegin},
		{"VPORT", 0x0500, dwgSentinelVportBegin},
		{"APPID", 0x0512, dwgSentinelAppidBegin},
		{"DIMSTYLE", 0x0522, dwgSentinelDimstyleBegin},
		{"VX", 0x069F, dwgSentinelVXBegin},
	}

	out := parsedAC1009Summary{
		layers: make(map[string]bool),
	}
	numLayers := 0

	for _, tc := range tableChecks {
		recSize := int(binary.LittleEndian.Uint16(data[tc.hdrOffset : tc.hdrOffset+2]))
		recCount := int(binary.LittleEndian.Uint16(data[tc.hdrOffset+2 : tc.hdrOffset+4]))
		addr := int(binary.LittleEndian.Uint32(data[tc.hdrOffset+6 : tc.hdrOffset+10]))
		if addr < 16 || addr+recSize*recCount+16 > len(data) {
			t.Fatalf("%s: table %s out of bounds addr=0x%X size=%d count=%d", label, tc.name, addr, recSize, recCount)
		}
		if !bytes.Equal(data[addr-16:addr], tc.begSent[:]) {
			t.Fatalf("%s: table %s missing BEGIN sentinel", label, tc.name)
		}
		endSent := dwgInvertSentinel(tc.begSent)
		endPos := addr + recSize*recCount
		if !bytes.Equal(data[endPos:endPos+16], endSent[:]) {
			t.Fatalf("%s: table %s missing END sentinel", label, tc.name)
		}
		for i := range recCount {
			rec := data[addr+i*recSize : addr+(i+1)*recSize]
			crcStored := binary.LittleEndian.Uint16(rec[recSize-2:])
			crcCalc := dwgCRC16(0xC0C1, rec[:recSize-2])
			if crcStored != crcCalc {
				t.Fatalf("%s: table %s record %d CRC mismatch 0x%04X != 0x%04X", label, tc.name, i, crcStored, crcCalc)
			}
			if tc.name == "LAYER" {
				rawName := rec[1:33]
				if nul := bytes.IndexByte(rawName, 0); nul >= 0 {
					rawName = rawName[:nul]
				}
				nameStr := strings.TrimSpace(string(rawName))
				out.layers[nameStr] = true
				numLayers++
			}
		}
	}

	// 3. Parse and verify every entity inside ENTITIES section
	pos := entStart
	activePolylineOffset := -1
	for pos < entEnd {
		if pos+8 > entEnd {
			t.Fatalf("%s: truncated entity header at 0x%X", label, pos)
		}
		etype := data[pos]
		flag := data[pos+1]
		size := int(binary.LittleEndian.Uint16(data[pos+2 : pos+4]))
		layerIdx := int(binary.LittleEndian.Uint16(data[pos+4 : pos+6]))
		opts := binary.LittleEndian.Uint16(data[pos+6 : pos+8])
		if size < 10 || pos+size > entEnd {
			t.Fatalf("%s: invalid entity size %d at 0x%X", label, size, pos)
		}
		if layerIdx < 0 || layerIdx >= numLayers {
			t.Fatalf("%s: entity at 0x%X references invalid layer index %d (numLayers=%d)", label, pos, layerIdx, numLayers)
		}
		crcStored := binary.LittleEndian.Uint16(data[pos+size-2 : pos+size])
		crcCalc := dwgCRC16(0xC0C1, data[pos:pos+size-2])
		if crcStored != crcCalc {
			t.Fatalf("%s: entity type %d at 0x%X CRC mismatch 0x%04X != 0x%04X", label, etype, pos, crcStored, crcCalc)
		}

		switch etype {
		case dwgEntityTypePolyline:
			if activePolylineOffset != -1 {
				t.Fatalf("%s: nested POLYLINE without SEQEND at 0x%X", label, pos)
			}
			if flag&dwgFlagR11HasAttribs == 0 {
				t.Fatalf("%s: POLYLINE at 0x%X missing HAS_ATTRIBS (0x80) flag", label, pos)
			}
			if opts&dwgOptsPolylineFlag == 0 || data[pos+8]&0x01 == 0 {
				t.Fatalf("%s: expected closed 2D POLYLINE flag=1 at 0x%X", label, pos)
			}
			activePolylineOffset = pos
			out.polylineCount++
		case dwgEntityTypeVertex:
			if activePolylineOffset == -1 {
				t.Fatalf("%s: orphan VERTEX outside POLYLINE at 0x%X", label, pos)
			}
			vx := math.Float64frombits(binary.LittleEndian.Uint64(data[pos+8 : pos+16]))
			vy := math.Float64frombits(binary.LittleEndian.Uint64(data[pos+16 : pos+24]))
			if math.IsNaN(vx) || math.IsInf(vx, 0) || math.IsNaN(vy) || math.IsInf(vy, 0) {
				t.Fatalf("%s: non-finite VERTEX coordinate (%v, %v)", label, vx, vy)
			}
			out.vertexCount++
		case dwgEntityTypeSeqend:
			if activePolylineOffset == -1 {
				t.Fatalf("%s: orphan SEQEND at 0x%X", label, pos)
			}
			beginAddr := int(binary.LittleEndian.Uint32(data[pos+8 : pos+12]))
			if beginAddr != activePolylineOffset {
				t.Fatalf("%s: SEQEND begin_addr_r11=0x%X does not match parent POLYLINE 0x%X", label, beginAddr, activePolylineOffset)
			}
			activePolylineOffset = -1
			out.seqendCount++
		case dwgEntityType3DFace:
			if size != 106 {
				t.Fatalf("%s: expected 106-byte 3DFACE, got %d", label, size)
			}
			for c := range 12 {
				val := math.Float64frombits(binary.LittleEndian.Uint64(data[pos+8+c*8 : pos+16+c*8]))
				if math.IsNaN(val) || math.IsInf(val, 0) {
					t.Fatalf("%s: non-finite 3DFACE coordinate at 0x%X", label, pos)
				}
			}
			out.face3DCount++
		default:
			t.Fatalf("%s: unexpected entity type %d at 0x%X", label, etype, pos)
		}
		pos += size
	}
	if activePolylineOffset != -1 {
		t.Fatalf("%s: unclosed POLYLINE missing SEQEND", label)
	}

	// 4. Verify BLOCK_ENTITIES, EXTRA_ENTITIES, and AUXHEADER sentinels + AuxHeader CRC-16
	if !bytes.Equal(data[blkStart-16:blkStart], dwgSentinelBlockEntBegin[:]) {
		t.Fatalf("%s: missing BLOCK_ENTITIES_BEGIN sentinel", label)
	}
	if !bytes.Equal(data[extStart-16:extStart], dwgSentinelExtraEntBegin[:]) {
		t.Fatalf("%s: missing EXTRA_ENTITIES_BEGIN sentinel", label)
	}
	auxSentPos := extStart + 16
	if !bytes.Equal(data[auxSentPos:auxSentPos+16], dwgSentinelAuxBegin[:]) {
		t.Fatalf("%s: missing AUXHEADER_BEGIN sentinel", label)
	}
	auxData := data[auxSentPos+16 : auxSentPos+16+136]
	auxCRCStored := binary.LittleEndian.Uint16(data[auxSentPos+16+136 : auxSentPos+16+138])
	auxCRCCalc := dwgCRC16(0xC0C1, auxData)
	if auxCRCStored != auxCRCCalc {
		t.Fatalf("%s: AuxHeader CRC mismatch 0x%04X != 0x%04X", label, auxCRCStored, auxCRCCalc)
	}
	auxEnd := dwgInvertSentinel(dwgSentinelAuxBegin)
	if !bytes.Equal(data[auxSentPos+16+138:], auxEnd[:]) {
		t.Fatalf("%s: missing or trailing bytes after AUXHEADER_END sentinel", label)
	}

	return out
}
