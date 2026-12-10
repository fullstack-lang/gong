// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/lib/svg/go/models"
)

// ux_form updates the current form if there is one
func (probe *Probe) ux_form() {
	var formGroup *form.FormGroup
	for fg := range probe.formStage.FormGroups {
		formGroup = fg
	}
	if formGroup != nil {
		if onSave, ok := formGroup.OnSave.(FormCallbackIF); ok {
			if onSave.GetCreationMode() {
				FillUpFormFromGongstructName(probe, onSave.GetGongstructName(), true)
			} else {
				FillUpFormFromGongstruct(onSave.GetInstance(), probe)
			}
		}
	}
}

func FillUpFormFromGongstructName(
	probe *Probe,
	gongstructName string,
	isNewInstance bool,
) {
	formStage := probe.formStage
	formStage.Reset()

	var prefix string

	if isNewInstance {
		prefix = ""
	} else {
		prefix = ""
	}

	switch gongstructName {
	// insertion point
	case "Animate":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Animate Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__AnimateFormCallback(
			nil,
			probe,
			formGroup,
		)
		animate := new(models.Animate)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(animate, formGroup, probe)
	case "Circle":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Circle Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__CircleFormCallback(
			nil,
			probe,
			formGroup,
		)
		circle := new(models.Circle)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(circle, formGroup, probe)
	case "Condition":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Condition Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ConditionFormCallback(
			nil,
			probe,
			formGroup,
		)
		condition := new(models.Condition)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(condition, formGroup, probe)
	case "ControlPoint":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "ControlPoint Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ControlPointFormCallback(
			nil,
			probe,
			formGroup,
		)
		controlpoint := new(models.ControlPoint)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(controlpoint, formGroup, probe)
	case "Ellipse":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Ellipse Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__EllipseFormCallback(
			nil,
			probe,
			formGroup,
		)
		ellipse := new(models.Ellipse)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(ellipse, formGroup, probe)
	case "FileToDownload":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "FileToDownload Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__FileToDownloadFormCallback(
			nil,
			probe,
			formGroup,
		)
		filetodownload := new(models.FileToDownload)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(filetodownload, formGroup, probe)
	case "Layer":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Layer Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__LayerFormCallback(
			nil,
			probe,
			formGroup,
		)
		layer := new(models.Layer)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(layer, formGroup, probe)
	case "Line":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Line Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__LineFormCallback(
			nil,
			probe,
			formGroup,
		)
		line := new(models.Line)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(line, formGroup, probe)
	case "Link":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Link Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__LinkFormCallback(
			nil,
			probe,
			formGroup,
		)
		link := new(models.Link)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(link, formGroup, probe)
	case "LinkAnchoredPath":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "LinkAnchoredPath Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__LinkAnchoredPathFormCallback(
			nil,
			probe,
			formGroup,
		)
		linkanchoredpath := new(models.LinkAnchoredPath)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(linkanchoredpath, formGroup, probe)
	case "LinkAnchoredText":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "LinkAnchoredText Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__LinkAnchoredTextFormCallback(
			nil,
			probe,
			formGroup,
		)
		linkanchoredtext := new(models.LinkAnchoredText)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(linkanchoredtext, formGroup, probe)
	case "MenuItem":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "MenuItem Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__MenuItemFormCallback(
			nil,
			probe,
			formGroup,
		)
		menuitem := new(models.MenuItem)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(menuitem, formGroup, probe)
	case "Path":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Path Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__PathFormCallback(
			nil,
			probe,
			formGroup,
		)
		path := new(models.Path)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(path, formGroup, probe)
	case "Point":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Point Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__PointFormCallback(
			nil,
			probe,
			formGroup,
		)
		point := new(models.Point)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(point, formGroup, probe)
	case "Polygone":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Polygone Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__PolygoneFormCallback(
			nil,
			probe,
			formGroup,
		)
		polygone := new(models.Polygone)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(polygone, formGroup, probe)
	case "Polyline":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Polyline Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__PolylineFormCallback(
			nil,
			probe,
			formGroup,
		)
		polyline := new(models.Polyline)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(polyline, formGroup, probe)
	case "Rect":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Rect Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__RectFormCallback(
			nil,
			probe,
			formGroup,
		)
		rect := new(models.Rect)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(rect, formGroup, probe)
	case "RectAnchoredPath":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "RectAnchoredPath Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__RectAnchoredPathFormCallback(
			nil,
			probe,
			formGroup,
		)
		rectanchoredpath := new(models.RectAnchoredPath)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(rectanchoredpath, formGroup, probe)
	case "RectAnchoredPngImage":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "RectAnchoredPngImage Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__RectAnchoredPngImageFormCallback(
			nil,
			probe,
			formGroup,
		)
		rectanchoredpngimage := new(models.RectAnchoredPngImage)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(rectanchoredpngimage, formGroup, probe)
	case "RectAnchoredRect":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "RectAnchoredRect Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__RectAnchoredRectFormCallback(
			nil,
			probe,
			formGroup,
		)
		rectanchoredrect := new(models.RectAnchoredRect)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(rectanchoredrect, formGroup, probe)
	case "RectAnchoredText":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "RectAnchoredText Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__RectAnchoredTextFormCallback(
			nil,
			probe,
			formGroup,
		)
		rectanchoredtext := new(models.RectAnchoredText)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(rectanchoredtext, formGroup, probe)
	case "RectLinkLink":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "RectLinkLink Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__RectLinkLinkFormCallback(
			nil,
			probe,
			formGroup,
		)
		rectlinklink := new(models.RectLinkLink)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(rectlinklink, formGroup, probe)
	case "SVG":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SVG Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SVGFormCallback(
			nil,
			probe,
			formGroup,
		)
		svg := new(models.SVG)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(svg, formGroup, probe)
	case "SvgText":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SvgText Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SvgTextFormCallback(
			nil,
			probe,
			formGroup,
		)
		svgtext := new(models.SvgText)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(svgtext, formGroup, probe)
	case "Text":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Text Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__TextFormCallback(
			nil,
			probe,
			formGroup,
		)
		text := new(models.Text)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(text, formGroup, probe)
	}
	formStage.Commit()
}
