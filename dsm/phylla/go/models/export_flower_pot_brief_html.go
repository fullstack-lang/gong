package models

import (
	"encoding/base64"
	"strings"
)

// FlowerPotBriefImages holds the 6 rendered PNG payloads (raw bytes) for the editorial brief PDF.
type FlowerPotBriefImages struct {
	GardenHeroPNG          []byte
	EmptyHighAnglePNG      []byte
	EmptyPerspectivePNG    []byte
	EmptyTopPNG            []byte
	EmptyBottomPNG         []byte
	EmptyNestedShippingPNG []byte
}

func pngDataURI(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)
}

// GenerateFlowerPotBriefHTML builds a minimalist 5-page A4 HTML document ready for
// headless Chrome --print-to-pdf conversion:
//   - Page 1: Hero Mediterranean garden render + title "phylla flower pot" + story + credits
//   - Page 2: 2 large studio renders (elevated 3/4 best profile + classic 3/4 profile)
//   - Page 3: 2 large studio renders (top/interior view + underside foot rim view)
//   - Page 4: 1 full-page studio render (3 unrotated pots nested for shipping)
//   - Page 5: Full A4 portrait 2D orthographic technical drawings with millimeter dimensions
func GenerateFlowerPotBriefHTML(plant *PlantAbstract, imgs FlowerPotBriefImages) (string, FlowerPotBriefSpecs, bool) {
	svg2D, specs, ok := GenerateFlowerPot2DTechnicalSheetSVG(plant)
	if !ok {
		return "", FlowerPotBriefSpecs{}, false
	}

	gardenURI := pngDataURI(imgs.GardenHeroPNG)
	highURI := pngDataURI(imgs.EmptyHighAnglePNG)
	perspURI := pngDataURI(imgs.EmptyPerspectivePNG)
	topURI := pngDataURI(imgs.EmptyTopPNG)
	botURI := pngDataURI(imgs.EmptyBottomPNG)
	shipURI := pngDataURI(imgs.EmptyNestedShippingPNG)

	var sb strings.Builder
	sb.WriteString(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8"/>
<title>phylla flower pot</title>
<style>
  @page {
    size: A4 portrait;
    margin: 0;
  }
  * {
    box-sizing: border-box;
    -webkit-print-color-adjust: exact !important;
    print-color-adjust: exact !important;
  }
  html, body {
    margin: 0;
    padding: 0;
    background: #fdfcf9;
    color: #26211d;
    font-family: -apple-system, BlinkMacSystemFont, "Helvetica Neue", "Segoe UI", Arial, sans-serif;
    line-height: 1.48;
  }
  .page {
    width: 210mm;
    height: 297mm;
    padding: 16mm;
    background: #fdfcf9;
    position: relative;
    overflow: hidden;
    page-break-after: always;
    break-after: page;
    display: flex;
    flex-direction: column;
  }
  .page:last-child {
    page-break-after: auto;
    break-after: auto;
  }
  .hero-frame {
    width: 100%;
    height: 186mm;
    border-radius: 2.5mm;
    overflow: hidden;
    border: 0.3mm solid #dfd6cb;
    background: #efe9e0;
    margin-bottom: 10mm;
  }
  .hero-frame img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
  h1.title {
    font-family: Georgia, "Times New Roman", serif;
    font-size: 24pt;
    font-weight: 400;
    line-height: 1.16;
    margin: 0 0 6mm 0;
    color: #1f1a17;
    letter-spacing: -0.01em;
  }
  .cover-grid {
    display: grid;
    grid-template-columns: 1.55fr 1fr;
    gap: 8mm;
    align-items: start;
  }
  .story {
    font-family: Georgia, "Times New Roman", serif;
    font-size: 11pt;
    line-height: 1.62;
    color: #312b26;
    margin: 0;
  }
  .authors-card {
    background: #f5efe7;
    border-left: 2.5px solid #8f432b;
    padding: 4.5mm 5.2mm;
    border-radius: 0 1.8mm 1.8mm 0;
  }
  .author-row {
    margin-bottom: 2.6mm;
  }
  .author-row:last-child {
    margin-bottom: 0;
  }
  .author-role {
    font-size: 7.5pt;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    color: #7c6f64;
  }
  .author-name {
    font-size: 10.8pt;
    font-weight: 600;
    color: #1f1a17;
  }
  .studio-pair {
    display: grid;
    grid-template-columns: 1fr;
    grid-template-rows: 1fr 1fr;
    gap: 7mm;
    width: 100%;
    height: 100%;
  }
  .studio-single {
    width: 100%;
    height: 100%;
  }
  .studio-card {
    background: #f0efed;
    border: 0.3mm solid #dfd6cb;
    border-radius: 2.5mm;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
  }
  .studio-card img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
  .drawing-page {
    padding: 9mm 10mm;
    justify-content: center;
    align-items: center;
  }
  .drawing-box {
    width: 100%;
    height: 100%;
    background: #fdfcf9;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .drawing-box svg {
    width: 100%;
    height: 100%;
    max-width: 100%;
    max-height: 100%;
  }
</style>
</head>
<body>

<!-- =========================== PAGE 1 =========================== -->
<section class="page">
  <div class="hero-frame">
    <img src="` + gardenURI + `" alt="phylla flower pot"/>
  </div>

  <h1 class="title">phylla flower pot</h1>

  <div class="cover-grid">
    <p class="story">
      Half of the plant kingdom grows in spirals, defined by a precise mathematical <em>growth curve</em>. This project turns that natural equation into a functional, stackable vessel. A dialogue between design and mathematics, the pot brings botanical geometry back to the garden.
    </p>
    <div class="authors-card">
      <div class="author-row">
        <div class="author-role">Designer</div>
        <div class="author-name">Itamar Burstein</div>
      </div>
      <div class="author-row">
        <div class="author-role">Mathematician</div>
        <div class="author-name">Thomas Peugeot</div>
      </div>
    </div>
  </div>
</section>

<!-- =========================== PAGE 2 =========================== -->
<section class="page">
  <div class="studio-pair">
    <div class="studio-card"><img src="` + highURI + `" alt=""/></div>
    <div class="studio-card"><img src="` + perspURI + `" alt=""/></div>
  </div>
</section>

<!-- =========================== PAGE 3 =========================== -->
<section class="page">
  <div class="studio-pair">
    <div class="studio-card"><img src="` + topURI + `" alt=""/></div>
    <div class="studio-card"><img src="` + botURI + `" alt=""/></div>
  </div>
</section>

<!-- =========================== PAGE 4 =========================== -->
<section class="page">
  <div class="studio-single">
    <div class="studio-card"><img src="` + shipURI + `" alt=""/></div>
  </div>
</section>

<!-- =========================== PAGE 5 =========================== -->
<section class="page drawing-page">
  <div class="drawing-box">
    ` + svg2D + `
  </div>
</section>

</body>
</html>`)

	return sb.String(), specs, true
}
