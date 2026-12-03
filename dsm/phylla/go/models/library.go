package models

import "math"

type RenderingPrecision string

const (
	RenderingPrecisionDraft    RenderingPrecision = "Draft"
	RenderingPrecisionPreview  RenderingPrecision = "Preview"
	RenderingPrecisionStandard RenderingPrecision = "Standard"
	RenderingPrecisionHigh     RenderingPrecision = "High"
)

const DefaultRenderingPrecision = RenderingPrecisionStandard

func NormalizeRenderingPrecision(p RenderingPrecision) RenderingPrecision {
	switch p {
	case RenderingPrecisionDraft, RenderingPrecisionPreview, RenderingPrecisionStandard, RenderingPrecisionHigh:
		return p
	default:
		return DefaultRenderingPrecision
	}
}

func (p RenderingPrecision) Scales() (resScale float64, samplesScale float64) {
	switch NormalizeRenderingPrecision(p) {
	case RenderingPrecisionDraft:
		return 0.50, 0.25
	case RenderingPrecisionPreview:
		return 0.75, 0.50
	case RenderingPrecisionHigh:
		return 1.50, 2.00
	default:
		return 1.00, 1.00
	}
}

func (p RenderingPrecision) ScaleResolution(baseRes int) int {
	resScale, _ := p.Scales()
	scaled := int(math.Round(float64(baseRes)*resScale/2.0)) * 2
	if scaled < 64 {
		scaled = 64
	}
	return scaled
}

func (p RenderingPrecision) ScaleSamples(baseSamples int) int {
	_, samplesScale := p.Scales()
	scaled := int(math.Round(float64(baseSamples) * samplesScale))
	if scaled < 16 {
		scaled = 16
	}
	return scaled
}

func ResolvePlantRenderingPrecision(plant *PlantAbstract) RenderingPrecision {
	if plant == nil {
		return DefaultRenderingPrecision
	}
	for lib := plant.GetOwningLibrary(); lib != nil; lib = lib.GetOwningLibrary() {
		if lib.RenderingPrecision != "" {
			return NormalizeRenderingPrecision(lib.RenderingPrecision)
		}
		if lib.IsRootLibrary {
			break
		}
	}
	return DefaultRenderingPrecision
}

type Library struct {

	// DSM mandatory
	//gong:text
	Name string

	// DSM specific
	Plants []*PlantAbstract

	// end of DSM specific
	SubLibraries []*Library

	NbPixPerCharacter float64 // stored at the root Library only

	//gong:width 600 gong:height 300
	LogoSVGFile string // the content of the logo file, used for the static site generation

	RenderingPrecision RenderingPrecision

	LibraryAbstractFields
	AbstractTypeFields

	// There is one and only one root library per stage.
	IsRootLibrary bool

	objects []AbstractType
}
