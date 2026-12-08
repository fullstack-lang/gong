package models

import (
	"math"
	"testing"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func TestBuildSVGRectAnchoredPaths_StrokeIcon24(t *testing.T) {
	raw := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
		<title>Ignored title</title>
		<defs><path d="M0 0 L10 10"/></defs>
		<rect x="2" y="4" width="20" height="16" rx="2"/>
		<line x1="2" y1="10" x2="22" y2="10"/>
	</svg>`

	paths := buildSVGRectAnchoredPaths("Payment Gateway", raw, svg.RECT_TOP_LEFT, 10.0, 11.0, 18.0, "#757575")
	if len(paths) != 2 {
		t.Fatalf("expected 2 RectAnchoredPaths (title and defs skipped), got %d", len(paths))
	}

	wantScale := 18.0 / 24.0
	for i, p := range paths {
		if math.Abs(p.AppliedScaling-wantScale) > 1e-6 {
			t.Errorf("path[%d] AppliedScaling = %v, want %v", i, p.AppliedScaling, wantScale)
		}
		if math.Abs(p.X_Offset-10.0) > 1e-6 || math.Abs(p.Y_Offset-11.0) > 1e-6 {
			t.Errorf("path[%d] offsets = (%v, %v), want (10, 11)", i, p.X_Offset, p.Y_Offset)
		}
		if p.Color != "none" || p.FillOpacity != 0 {
			t.Errorf("path[%d] fill = (%q, %v), want (\"none\", 0)", i, p.Color, p.FillOpacity)
		}
		if p.Stroke != "#757575" || p.StrokeWidth != 2.0 || p.StrokeOpacity != 1.0 {
			t.Errorf("path[%d] stroke = (%q, width=%v, opacity=%v), want (\"#757575\", 2.0, 1.0)",
				i, p.Stroke, p.StrokeWidth, p.StrokeOpacity)
		}
		if p.Transform != "" {
			t.Errorf("path[%d] Transform = %q, want empty string for cross-renderer parity", i, p.Transform)
		}
		if p.RectAnchorType != svg.RECT_TOP_LEFT {
			t.Errorf("path[%d] RectAnchorType = %q, want %q", i, p.RectAnchorType, svg.RECT_TOP_LEFT)
		}
	}
}

func TestBuildSVGRectAnchoredPaths_MaterialSymbolsNegativeViewBox(t *testing.T) {
	raw := `<svg xmlns="http://www.w3.org/2000/svg" height="24px" viewBox="0 -960 960 960" width="24px">
		<path d="M160-160v-640h640v640H160Z"/>
	</svg>`

	paths := buildSVGRectAnchoredPaths("Participant", raw, svg.RECT_TOP_LEFT, 12.0, -42.0, 24.0, "#333333")
	if len(paths) != 1 {
		t.Fatalf("expected 1 path, got %d", len(paths))
	}

	p := paths[0]
	wantScale := 24.0 / 960.0 // 0.025
	if math.Abs(p.AppliedScaling-wantScale) > 1e-9 {
		t.Errorf("AppliedScaling = %v, want %v", p.AppliedScaling, wantScale)
	}
	// minY = -960 => yOffset = -42 - 0.025*(-960) = -18
	if math.Abs(p.X_Offset-12.0) > 1e-6 || math.Abs(p.Y_Offset-(-18.0)) > 1e-6 {
		t.Errorf("offsets = (%v, %v), want (12, -18)", p.X_Offset, p.Y_Offset)
	}
	if p.Color != "#333333" || p.FillOpacity != 1.0 {
		t.Errorf("fill = (%q, %v), want (\"#333333\", 1.0)", p.Color, p.FillOpacity)
	}
	if p.Stroke != "none" {
		t.Errorf("stroke = %q, want \"none\"", p.Stroke)
	}
}

func TestBuildSVGRectAnchoredPaths_MultiShapeGroupsAndHitboxSkip(t *testing.T) {
	raw := `<?xml version="1.0" encoding="UTF-8"?>
	<!-- Duotone icon with invisible hitbox -->
	<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
		<path d="M0 0h24v24H0z" fill="none"/>
		<g fill="#1976D2" stroke="#0D47A1" stroke-width="1.5">
			<circle cx="12" cy="8" r="4" fill-opacity="0.2"/>
			<ellipse cx="12" cy="18" rx="7" ry="3" style="fill-opacity: 0.25; stroke-opacity: 0.9"/>
			<polygon points="10,2 14,2 12,5"/>
			<polyline points="8,18 11,20 16,16" fill="none"/>
		</g>
	</svg>`

	paths := buildSVGRectAnchoredPaths("Customer", raw, svg.RECT_LEFT, 10.0, -12.0, 24.0, "#333333")
	if len(paths) != 4 {
		t.Fatalf("expected 4 visible paths (invisible hitbox skipped), got %d", len(paths))
	}

	if paths[0].Color != "#1976D2" || math.Abs(paths[0].FillOpacity-0.2) > 1e-6 {
		t.Errorf("circle fill = (%q, %v), want (\"#1976D2\", 0.2)", paths[0].Color, paths[0].FillOpacity)
	}
	if paths[0].Stroke != "#0D47A1" || paths[0].StrokeOpacity != 1.0 {
		t.Errorf("circle stroke = (%q, %v), want (\"#0D47A1\", 1.0)", paths[0].Stroke, paths[0].StrokeOpacity)
	}
	if math.Abs(paths[1].FillOpacity-0.25) > 1e-6 || math.Abs(paths[1].StrokeOpacity-0.9) > 1e-6 {
		t.Errorf("ellipse inline style opacities = (fill=%v, stroke=%v), want (0.25, 0.9)",
			paths[1].FillOpacity, paths[1].StrokeOpacity)
	}
	if paths[3].Color != "none" || paths[3].Stroke != "#0D47A1" {
		t.Errorf("polyline fill/stroke = (%q, %q), want (\"none\", \"#0D47A1\")", paths[3].Color, paths[3].Stroke)
	}
}

func TestBuildSVGRectAnchoredPaths_BarePathFallback(t *testing.T) {
	paths := buildSVGRectAnchoredPaths("Data", "M 2 2 H 22 V 22 H 2 Z", svg.RECT_LEFT, 4.0, -8.0, 16.0, "#555555")
	if len(paths) != 1 {
		t.Fatalf("expected 1 path for bare path definition, got %d", len(paths))
	}
	wantScale := 16.0 / 24.0
	if math.Abs(paths[0].AppliedScaling-wantScale) > 1e-6 {
		t.Errorf("AppliedScaling = %v, want %v", paths[0].AppliedScaling, wantScale)
	}
}

func TestBuildSVGRectAnchoredPaths_48x48Variants(t *testing.T) {
	// 1. 24x24 viewBox scaled up to 48x48 targetSize
	svg24 := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20"/></svg>`
	p24to48 := buildSVGRectAnchoredPaths("Icon24To48", svg24, svg.RECT_TOP_LEFT, 12.0, -54.0, SVGIconSize48, "#333333")
	if len(p24to48) != 1 {
		t.Fatalf("expected 1 path, got %d", len(p24to48))
	}
	if math.Abs(p24to48[0].AppliedScaling-2.0) > 1e-6 {
		t.Errorf("24->48 AppliedScaling = %v, want 2.0", p24to48[0].AppliedScaling)
	}
	if math.Abs(p24to48[0].X_Offset-12.0) > 1e-6 || math.Abs(p24to48[0].Y_Offset-(-54.0)) > 1e-6 {
		t.Errorf("24->48 offsets = (%v, %v), want (12, -54)", p24to48[0].X_Offset, p24to48[0].Y_Offset)
	}

	// 2. Native 48x48 viewBox at 48x48 targetSize
	svg48 := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 48 48"><circle cx="24" cy="24" r="20"/></svg>`
	p48 := buildSVGRectAnchoredPaths("Icon48", svg48, svg.RECT_LEFT, 10.0, -24.0, SVGIconSize48, "#1976D2")
	if len(p48) != 1 {
		t.Fatalf("expected 1 path, got %d", len(p48))
	}
	if math.Abs(p48[0].AppliedScaling-1.0) > 1e-6 {
		t.Errorf("48->48 AppliedScaling = %v, want 1.0", p48[0].AppliedScaling)
	}

	// 3. Material Symbols 48px optical size (viewBox="0 -960 960 960") at 48x48 targetSize
	svgMat48 := `<svg xmlns="http://www.w3.org/2000/svg" height="48px" viewBox="0 -960 960 960" width="48px"><path d="M120-120v-720h720v720H120Z"/></svg>`
	pMat48 := buildSVGRectAnchoredPaths("Mat48", svgMat48, svg.RECT_TOP_LEFT, 12.0, 6.0, SVGIconSize48, "#333333")
	if len(pMat48) != 1 {
		t.Fatalf("expected 1 path, got %d", len(pMat48))
	}
	if math.Abs(pMat48[0].AppliedScaling-0.05) > 1e-9 {
		t.Errorf("Material 960->48 AppliedScaling = %v, want 0.05", pMat48[0].AppliedScaling)
	}
	// minY = -960 => yOffset = 6.0 - 0.05*(-960) = 54.0
	if math.Abs(pMat48[0].Y_Offset-54.0) > 1e-6 {
		t.Errorf("Material 960->48 Y_Offset = %v, want 54.0", pMat48[0].Y_Offset)
	}

	// 4. Bare path on a 48x48 grid
	pBare48 := buildSVGRectAnchoredPaths("Bare48", "M 4 4 H 44 V 44 H 4 Z", svg.RECT_LEFT, 6.0, -24.0, SVGIconSize48, "#555555")
	if len(pBare48) != 1 {
		t.Fatalf("expected 1 path for 48x48 bare path, got %d", len(pBare48))
	}
	if math.Abs(pBare48[0].AppliedScaling-1.0) > 1e-6 {
		t.Errorf("Bare 48->48 AppliedScaling = %v, want 1.0", pBare48[0].AppliedScaling)
	}

	// 5. Nested <g transform="scale(3)"> inside a 48x48 viewBox (e.g. 16x16 icon exported as 48x48)
	svgTransformed := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48"><g transform="translate(0,0) scale(3)" stroke="#2E7D32" stroke-width="1"><path d="M 2 2 H 14 V 14 H 2 Z"/></g></svg>`
	pTf := buildSVGRectAnchoredPaths("Heli48", svgTransformed, svg.RECT_TOP_LEFT, 12.0, -54.0, SVGIconSize48, "#2E7D32")
	if len(pTf) != 1 {
		t.Fatalf("expected 1 transformed path, got %d", len(pTf))
	}
	if math.Abs(pTf[0].AppliedScaling-1.0) > 1e-6 {
		t.Errorf("transformed 48->48 AppliedScaling = %v, want 1.0", pTf[0].AppliedScaling)
	}
	if pTf[0].Definition != "M 6 6 L 42 6 L 42 42 L 6 42 Z" {
		t.Errorf("transformed path Definition = %q, want %q", pTf[0].Definition, "M 6 6 L 42 6 L 42 42 L 6 42 Z")
	}
	if math.Abs(pTf[0].StrokeWidth-3.0) > 1e-6 {
		t.Errorf("transformed StrokeWidth = %v, want 3.0", pTf[0].StrokeWidth)
	}
}
