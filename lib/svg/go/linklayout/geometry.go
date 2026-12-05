package linklayout

import "math"

// Orientation mirrors svg/doc/dsm OrientationType values without coupling to a specific stage package.
type Orientation string

const (
	OrientationHorizontal Orientation = "ORIENTATION_HORIZONTAL"
	OrientationVertical   Orientation = "ORIENTATION_VERTICAL"
)

// Side identifies which edge of a rectangle a link attaches to.
type Side int

const (
	SideLeft Side = iota
	SideRight
	SideTop
	SideBottom
)

// Point is a 2D point in SVG canvas coordinates.
type Point struct {
	X float64
	Y float64
}

// Segment is an axis-aligned polyline segment of a routed link.
type Segment struct {
	Start       Point
	End         Point
	Orientation Orientation
}

func (s Segment) Length() float64 {
	return math.Abs(s.End.X-s.Start.X) + math.Abs(s.End.Y-s.Start.Y)
}

// Box is an axis-aligned rectangle obstacle / endpoint in SVG coordinates.
type Box struct {
	ID     string
	X      float64
	Y      float64
	Width  float64
	Height float64
}

func (b Box) Right() float64   { return b.X + b.Width }
func (b Box) Bottom() float64  { return b.Y + b.Height }
func (b Box) CenterX() float64 { return b.X + 0.5*b.Width }
func (b Box) CenterY() float64 { return b.Y + 0.5*b.Height }

// LinkSpec describes either a fixed link (such as a composition spine) or a dependency link to optimize.
type LinkSpec struct {
	ID       string
	SourceID string
	TargetID string

	StartOrientation  Orientation
	EndOrientation    Orientation
	StartRatio        float64
	EndRatio          float64
	CornerOffsetRatio float64

	HasStartLabel bool
	HasEndLabel   bool
}

// LinkRoute holds the optimized LINK_TYPE_FLOATING_ORTHOGONAL parameters for a link.
type LinkRoute struct {
	ID                string
	StartOrientation  Orientation
	EndOrientation    Orientation
	StartRatio        float64
	EndRatio          float64
	CornerOffsetRatio float64
}

// Options tunes geometric clearances and aesthetic weights of the orthogonal link router.
type Options struct {
	CornerRadius     float64 // SVG corner arc radius (default 5.0)
	MinStubLength    float64 // Minimum perpendicular stub outside source/target box when bending (default 20.0)
	ObstacleMargin   float64 // Clearance padding around intermediate boxes (default 8.0)
	CrampedClearance float64 // Outward face clearance threshold below which a face feels cramped (default 40.0)
	CanvasMinX       float64 // Minimum allowed X coordinate for segments/detours (default 15.0)
	CanvasMinY       float64 // Minimum allowed Y coordinate for segments/detours (default 15.0)
	TrackSpacing     float64 // Minimum spacing between parallel segments in the same corridor (default 16.0)
	PortMarginPx     float64 // Inset from box corners so anchors clear rounded corners RX=15 (default 16.0)
}

// DefaultOptions returns balanced defaults matching Gong's lib/svg and DSM conventions.
func DefaultOptions() Options {
	return Options{
		CornerRadius:     5.0,
		MinStubLength:    20.0,
		ObstacleMargin:   8.0,
		CrampedClearance: 40.0,
		CanvasMinX:       15.0,
		CanvasMinY:       15.0,
		TrackSpacing:     16.0,
		PortMarginPx:     16.0,
	}
}

func (o Options) withDefaults() Options {
	def := DefaultOptions()
	if o.CornerRadius <= 0 {
		o.CornerRadius = def.CornerRadius
	}
	if o.MinStubLength <= 0 {
		o.MinStubLength = def.MinStubLength
	}
	if o.ObstacleMargin < 0 {
		o.ObstacleMargin = def.ObstacleMargin
	} else if o.ObstacleMargin == 0 {
		o.ObstacleMargin = def.ObstacleMargin
	}
	if o.CrampedClearance <= 0 {
		o.CrampedClearance = def.CrampedClearance
	}
	if o.CanvasMinX <= 0 {
		o.CanvasMinX = def.CanvasMinX
	}
	if o.CanvasMinY <= 0 {
		o.CanvasMinY = def.CanvasMinY
	}
	if o.TrackSpacing <= 0 {
		o.TrackSpacing = def.TrackSpacing
	}
	if o.PortMarginPx <= 0 {
		o.PortMarginPx = def.PortMarginPx
	}
	return o
}

// Problem bundles all boxes, fixed background links, and links to optimize.
type Problem struct {
	Boxes      []Box
	FixedLinks []LinkSpec
	Links      []LinkSpec
	Options    Options
}

type simulatedLink struct {
	route     LinkRoute
	segments  []Segment
	startFace Side
	endFace   Side
	startPt   Point
	endPt     Point
	bends     int
}

func pointToRectConnection(pt Point, b Box, dir Orientation) (Point, Side) {
	if dir == OrientationHorizontal {
		if pt.X <= b.X+0.5*b.Width {
			return Point{X: b.X, Y: pt.Y}, SideLeft
		}
		return Point{X: b.Right(), Y: pt.Y}, SideRight
	}
	if pt.Y <= b.Y+0.5*b.Height {
		return Point{X: pt.X, Y: b.Y}, SideTop
	}
	return Point{X: pt.X, Y: b.Bottom()}, SideBottom
}

// SimulateRoute computes the centerline orthogonal segments, attachment faces, and bend count
// using the exact geometry of lib/svg's LINK_TYPE_FLOATING_ORTHOGONAL (draw.segments.ts / link.go).
func SimulateRoute(src, dst Box, route LinkRoute, cornerRadius float64) (segments []Segment, startFace, endFace Side, bends int) {
	startDir := route.StartOrientation
	if startDir == "" {
		startDir = OrientationVertical
	}
	endDir := route.EndOrientation
	if endDir == "" {
		endDir = OrientationVertical
	}

	switch {
	case startDir == OrientationHorizontal && endDir == OrientationVertical:
		c1 := Point{
			X: dst.X + route.EndRatio*dst.Width,
			Y: src.Y + route.StartRatio*src.Height,
		}
		p0, sf := pointToRectConnection(c1, src, OrientationHorizontal)
		p2, ef := pointToRectConnection(c1, dst, OrientationVertical)
		segments = []Segment{
			{Start: p0, End: c1, Orientation: OrientationHorizontal},
			{Start: c1, End: p2, Orientation: OrientationVertical},
		}
		return segments, sf, ef, 1

	case startDir == OrientationVertical && endDir == OrientationHorizontal:
		c1 := Point{
			X: src.X + route.StartRatio*src.Width,
			Y: dst.Y + route.EndRatio*dst.Height,
		}
		p0, sf := pointToRectConnection(c1, src, OrientationVertical)
		p2, ef := pointToRectConnection(c1, dst, OrientationHorizontal)
		segments = []Segment{
			{Start: p0, End: c1, Orientation: OrientationVertical},
			{Start: c1, End: p2, Orientation: OrientationHorizontal},
		}
		return segments, sf, ef, 1

	case startDir == OrientationHorizontal && endDir == OrientationHorizontal:
		c1X := src.X + route.CornerOffsetRatio*src.Width
		c1Y := src.Y + route.StartRatio*src.Height
		c2Y := dst.Y + route.EndRatio*dst.Height
		if math.Abs(c1Y-c2Y) <= 2*cornerRadius {
			c1 := Point{X: c1X, Y: c1Y}
			p0, sf := pointToRectConnection(c1, src, OrientationHorizontal)
			p3, ef := pointToRectConnection(c1, dst, OrientationHorizontal)
			segments = []Segment{
				{Start: p0, End: p3, Orientation: OrientationHorizontal},
			}
			return segments, sf, ef, 0
		}
		c1 := Point{X: c1X, Y: c1Y}
		c2 := Point{X: c1X, Y: c2Y}
		p0, sf := pointToRectConnection(c1, src, OrientationHorizontal)
		p3, ef := pointToRectConnection(c2, dst, OrientationHorizontal)
		segments = []Segment{
			{Start: p0, End: c1, Orientation: OrientationHorizontal},
			{Start: c1, End: c2, Orientation: OrientationVertical},
			{Start: c2, End: p3, Orientation: OrientationHorizontal},
		}
		return segments, sf, ef, 2

	default: // OrientationVertical -> OrientationVertical
		c1X := src.X + route.StartRatio*src.Width
		c1Y := src.Y + route.CornerOffsetRatio*src.Height
		c2X := dst.X + route.EndRatio*dst.Width
		if math.Abs(c1X-c2X) <= 2*cornerRadius {
			c1 := Point{X: c1X, Y: c1Y}
			p0, sf := pointToRectConnection(c1, src, OrientationVertical)
			p3, ef := pointToRectConnection(c1, dst, OrientationVertical)
			segments = []Segment{
				{Start: p0, End: p3, Orientation: OrientationVertical},
			}
			return segments, sf, ef, 0
		}
		c1 := Point{X: c1X, Y: c1Y}
		c2 := Point{X: c2X, Y: c1Y}
		p0, sf := pointToRectConnection(c1, src, OrientationVertical)
		p3, ef := pointToRectConnection(c2, dst, OrientationVertical)
		segments = []Segment{
			{Start: p0, End: c1, Orientation: OrientationVertical},
			{Start: c1, End: c2, Orientation: OrientationHorizontal},
			{Start: c2, End: p3, Orientation: OrientationVertical},
		}
		return segments, sf, ef, 2
	}
}

func simulate(src, dst Box, route LinkRoute, cornerRadius float64) simulatedLink {
	segs, sf, ef, bends := SimulateRoute(src, dst, route, cornerRadius)
	var sp, ep Point
	if len(segs) > 0 {
		sp = segs[0].Start
		ep = segs[len(segs)-1].End
	}
	return simulatedLink{
		route:     route,
		segments:  segs,
		startFace: sf,
		endFace:   ef,
		startPt:   sp,
		endPt:     ep,
		bends:     bends,
	}
}

func validRatioBounds(dim, portMarginPx float64) (minR, maxR float64) {
	if dim <= 2*portMarginPx+4.0 {
		return 0.25, 0.75
	}
	minR = math.Max(0.14, portMarginPx/dim)
	maxR = math.Min(0.86, (dim-portMarginPx)/dim)
	if minR > maxR {
		return 0.5, 0.5
	}
	return minR, maxR
}

func isOutwardStubValid(anchor, next Point, face Side, minLen float64) bool {
	switch face {
	case SideLeft:
		return anchor.X-next.X >= minLen-1e-3
	case SideRight:
		return next.X-anchor.X >= minLen-1e-3
	case SideTop:
		return anchor.Y-next.Y >= minLen-1e-3
	case SideBottom:
		return next.Y-anchor.Y >= minLen-1e-3
	}
	return false
}

func isValidSimulatedRoute(src, dst Box, sim simulatedLink, opts Options) bool {
	if len(sim.segments) == 0 {
		return false
	}

	// Ensure start and end points lie within valid flat face margins of both boxes
	if sim.route.StartOrientation == OrientationHorizontal {
		minR, maxR := validRatioBounds(src.Height, opts.PortMarginPx)
		if sim.route.StartRatio < minR-1e-3 || sim.route.StartRatio > maxR+1e-3 {
			return false
		}
	} else {
		minR, maxR := validRatioBounds(src.Width, opts.PortMarginPx)
		if sim.route.StartRatio < minR-1e-3 || sim.route.StartRatio > maxR+1e-3 {
			return false
		}
	}

	if sim.route.EndOrientation == OrientationHorizontal {
		minR, maxR := validRatioBounds(dst.Height, opts.PortMarginPx)
		if sim.route.EndRatio < minR-1e-3 || sim.route.EndRatio > maxR+1e-3 {
			return false
		}
	} else {
		minR, maxR := validRatioBounds(dst.Width, opts.PortMarginPx)
		if sim.route.EndRatio < minR-1e-3 || sim.route.EndRatio > maxR+1e-3 {
			return false
		}
	}

	// For 0-bend collapsed segments, verify the snapped end point actually lands on dst's flat edge
	if sim.bends == 0 {
		seg := sim.segments[0]
		if seg.Orientation == OrientationHorizontal {
			minY := dst.Y + math.Min(opts.PortMarginPx, 0.25*dst.Height)
			maxY := dst.Bottom() - math.Min(opts.PortMarginPx, 0.25*dst.Height)
			if seg.End.Y < minY-1e-3 || seg.End.Y > maxY+1e-3 {
				return false
			}
			// Must exit src outward and enter dst from outside (not go through either box)
			if !isOutwardStubValid(seg.Start, seg.End, sim.startFace, 12.0) {
				return false
			}
			if !isOutwardStubValid(seg.End, seg.Start, sim.endFace, 12.0) {
				return false
			}
		} else {
			minX := dst.X + math.Min(opts.PortMarginPx, 0.25*dst.Width)
			maxX := dst.Right() - math.Min(opts.PortMarginPx, 0.25*dst.Width)
			if seg.End.X < minX-1e-3 || seg.End.X > maxX+1e-3 {
				return false
			}
			// Allow 12px minimum on straight 0-bend vertical links (covers 15px stacked tasks)
			if !isOutwardStubValid(seg.Start, seg.End, sim.startFace, 12.0) {
				return false
			}
			if !isOutwardStubValid(seg.End, seg.Start, sim.endFace, 12.0) {
				return false
			}
		}
	} else {
		first := sim.segments[0]
		last := sim.segments[len(sim.segments)-1]
		if !isOutwardStubValid(first.Start, first.End, sim.startFace, opts.MinStubLength) {
			return false
		}
		if !isOutwardStubValid(last.End, last.Start, sim.endFace, opts.MinStubLength) {
			return false
		}
	}

	// Check canvas bounds and ensure no non-terminal segment pierces src or dst
	for i, seg := range sim.segments {
		if math.Min(seg.Start.X, seg.End.X) < opts.CanvasMinX-1e-3 ||
			math.Min(seg.Start.Y, seg.End.Y) < opts.CanvasMinY-1e-3 {
			return false
		}
		if i > 0 {
			if ok, _ := segmentPiercesBox(seg, src, 2.0); ok {
				return false
			}
		}
		if i < len(sim.segments)-1 {
			if ok, _ := segmentPiercesBox(seg, dst, 2.0); ok {
				return false
			}
		}
	}

	return true
}

// segmentPiercesBox returns whether seg intersects box expanded by margin, along with overlap length.
func segmentPiercesBox(seg Segment, b Box, margin float64) (bool, float64) {
	rx1 := b.X - margin
	ry1 := b.Y - margin
	rx2 := b.Right() + margin
	ry2 := b.Bottom() + margin

	if seg.Orientation == OrientationHorizontal {
		y := seg.Start.Y
		if y <= ry1+0.5 || y >= ry2-0.5 {
			return false, 0
		}
		minX := math.Min(seg.Start.X, seg.End.X)
		maxX := math.Max(seg.Start.X, seg.End.X)
		ovStart := math.Max(minX, rx1)
		ovEnd := math.Min(maxX, rx2)
		if ovEnd-ovStart > 1.0 {
			return true, ovEnd - ovStart
		}
		return false, 0
	}

	x := seg.Start.X
	if x <= rx1+0.5 || x >= rx2-0.5 {
		return false, 0
	}
	minY := math.Min(seg.Start.Y, seg.End.Y)
	maxY := math.Max(seg.Start.Y, seg.End.Y)
	ovStart := math.Max(minY, ry1)
	ovEnd := math.Min(maxY, ry2)
	if ovEnd-ovStart > 1.0 {
		return true, ovEnd - ovStart
	}
	return false, 0
}

// segmentsCross returns true when an H-segment and a V-segment cross (including T-junctions away from shared endpoints).
func segmentsCross(a, b Segment) bool {
	if a.Orientation == b.Orientation {
		return false
	}
	h, v := a, b
	if a.Orientation == OrientationVertical {
		h, v = b, a
	}
	hMinX := math.Min(h.Start.X, h.End.X)
	hMaxX := math.Max(h.Start.X, h.End.X)
	vMinY := math.Min(v.Start.Y, v.End.Y)
	vMaxY := math.Max(v.Start.Y, v.End.Y)

	if hMaxX-hMinX < 1.0 || vMaxY-vMinY < 1.0 {
		return false
	}
	return v.Start.X >= hMinX-0.5 && v.Start.X <= hMaxX+0.5 &&
		h.Start.Y >= vMinY-0.5 && h.Start.Y <= vMaxY+0.5
}

// segmentsParallelOverlap returns whether two parallel segments are closer than minSep and overlap along their axis.
func segmentsParallelOverlap(a, b Segment, minSep float64) (bool, float64) {
	if a.Orientation != b.Orientation {
		return false, 0
	}
	if a.Orientation == OrientationHorizontal {
		if math.Abs(a.Start.Y-b.Start.Y) >= minSep {
			return false, 0
		}
		ovStart := math.Max(math.Min(a.Start.X, a.End.X), math.Min(b.Start.X, b.End.X))
		ovEnd := math.Min(math.Max(a.Start.X, a.End.X), math.Max(b.Start.X, b.End.X))
		if ovEnd-ovStart > 2.0 {
			return true, ovEnd - ovStart
		}
		return false, 0
	}

	if math.Abs(a.Start.X-b.Start.X) >= minSep {
		return false, 0
	}
	ovStart := math.Max(math.Min(a.Start.Y, a.End.Y), math.Min(b.Start.Y, b.End.Y))
	ovEnd := math.Min(math.Max(a.Start.Y, a.End.Y), math.Max(b.Start.Y, b.End.Y))
	if ovEnd-ovStart > 2.0 {
		return true, ovEnd - ovStart
	}
	return false, 0
}

// faceRayClearance returns the distance from anchor on ownerBox's face to the nearest other box along the outward normal.
func faceRayClearance(ownerID string, anchor Point, face Side, boxes []Box) float64 {
	best := math.MaxFloat64
	const halfBand = 8.0

	for _, ob := range boxes {
		if ob.ID == ownerID {
			continue
		}
		switch face {
		case SideTop:
			if ob.Bottom() <= anchor.Y+0.5 && anchor.X >= ob.X-halfBand && anchor.X <= ob.Right()+halfBand {
				if d := anchor.Y - ob.Bottom(); d >= 0 && d < best {
					best = d
				}
			}
		case SideBottom:
			if ob.Y >= anchor.Y-0.5 && anchor.X >= ob.X-halfBand && anchor.X <= ob.Right()+halfBand {
				if d := ob.Y - anchor.Y; d >= 0 && d < best {
					best = d
				}
			}
		case SideLeft:
			if ob.Right() <= anchor.X+0.5 && anchor.Y >= ob.Y-halfBand && anchor.Y <= ob.Bottom()+halfBand {
				if d := anchor.X - ob.Right(); d >= 0 && d < best {
					best = d
				}
			}
		case SideRight:
			if ob.X >= anchor.X-0.5 && anchor.Y >= ob.Y-halfBand && anchor.Y <= ob.Bottom()+halfBand {
				if d := ob.X - anchor.X; d >= 0 && d < best {
					best = d
				}
			}
		}
	}
	return best
}
