package models

import (
	"encoding/base64"
	"fmt"
	"log"
	"strings"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	ssg "github.com/fullstack-lang/gong/lib/ssg/go/models"
)

func (stager *Stager) exportWebsite() {
	fmt.Println("exportWebsite: Starting website export process...")
	stager.ssgStage.Reset()

	content := ssg.Content{
		Name:           "Root to project the website",
		MardownContent: "## Project website",
	}

	for _, lib := range stager.stage.GetInstancesSorted[*Library]() {
		fmt.Println("exportWebsite: Processing library:", lib.Name)
		chapter := &ssg.Chapter{
			Name:           lib.Name,
			MardownContent: "### " + lib.Name,
		}
		content.Chapters = append(content.Chapters, chapter)

		if len(lib.RootProducts) > 0 {
			page := &ssg.Page{
				Name:           "Products",
				MardownContent: "### Products\n",
			}
			for _, p := range lib.RootProducts {
				page.MardownContent += productToMD(p, 0)
			}

			allProducts := flattenProducts(lib.RootProducts)
			page.MardownContent += "\n\n#### Products Table\n\n"
			page.MardownContent += "| Prefix | Name | Description |\n"
			page.MardownContent += "|---|---|---|\n"
			for _, p := range allProducts {
				desc := strings.ReplaceAll(p.Description, "\n", " ")
				desc = strings.ReplaceAll(desc, "|", "\\|")
				page.MardownContent += fmt.Sprintf("| %s | %s | %s |\n", p.GetComputedPrefix(), p.Name, desc)
			}
			chapter.Pages = append(chapter.Pages, page)
		}

		if len(lib.RootTasks) > 0 {
			page := &ssg.Page{
				Name:           "Tasks",
				MardownContent: "### Tasks\n",
			}
			for _, t := range lib.RootTasks {
				page.MardownContent += taskToMD(t, 0)
			}

			allTasks := flattenTasks(lib.RootTasks)
			page.MardownContent += "\n\n#### Tasks Table\n\n"
			page.MardownContent += "| Prefix | Name | Description | Start | End | Completion | Inputs | Outputs |\n"
			page.MardownContent += "|---|---|---|---|---|---|---|---|\n"
			for _, t := range allTasks {
				desc := strings.ReplaceAll(t.Description, "\n", " ")
				desc = strings.ReplaceAll(desc, "|", "\\|")
				start := ""
				if !t.Start.IsZero() {
					start = t.Start.Format("2006-01-02")
				}
				end := ""
				if !t.End.IsZero() {
					end = t.End.Format("2006-01-02")
				}
				comp := ""
				if t.IsWithCompletion {
					comp = string(t.Completion)
				}
				var inputs, outputs []string
				for _, in := range t.Inputs {
					inputs = append(inputs, in.Name)
				}
				for _, out := range t.Outputs {
					outputs = append(outputs, out.Name)
				}

				page.MardownContent += fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s | %s |\n", t.GetComputedPrefix(), t.Name, desc, start, end, comp, strings.Join(inputs, ", "), strings.Join(outputs, ", "))
			}
			chapter.Pages = append(chapter.Pages, page)
		}

		if len(lib.RootResources) > 0 || len(lib.ResourceTasks) > 0 {
			page := &ssg.Page{
				Name:           "Resources",
				MardownContent: "### Resources\n",
			}
			for _, r := range lib.RootResources {
				page.MardownContent += resourceToMD(r, 0)
			}
			if len(lib.ResourceTasks) > 0 {
				page.MardownContent += "\n\n#### Resource-Task Allocations (RACI & Contribution)\n\n"
				page.MardownContent += "| Resource | Task | RACI | Contribution (%) |\n"
				page.MardownContent += "|---|---|---|---|\n"
				for _, rt := range lib.ResourceTasks {
					resName := ""
					if rt.Resource != nil {
						resName = strings.ReplaceAll(rt.Resource.Name, "|", "\\|")
					}
					taskName := ""
					if rt.Task != nil {
						taskName = strings.ReplaceAll(rt.Task.Name, "|", "\\|")
					}
					raci := ""
					if rt.RACI != "" && rt.RACI != RACI_NONE {
						raci = string(rt.RACI)
					}
					contrib := ""
					if rt.ContributionPercentage > 0 {
						contrib = fmt.Sprintf("%g%%", rt.ContributionPercentage)
					}
					page.MardownContent += fmt.Sprintf("| %s | %s | %s | %s |\n", resName, taskName, raci, contrib)
				}
			}
			chapter.Pages = append(chapter.Pages, page)
		}

		if len(lib.Notes) > 0 {
			page := &ssg.Page{
				Name:           "Notes",
				MardownContent: "### Notes\n",
			}
			for _, n := range lib.Notes {
				page.MardownContent += noteToMD(n, 0)
			}
			chapter.Pages = append(chapter.Pages, page)
		}

		if len(lib.Diagrams) > 0 {
			for _, diagram := range lib.Diagrams {
				fmt.Println("exportWebsite: Generating SVG for diagram:", diagram.Name)
				svgObject := stager.generateSvgObject(diagram)
				_ = svgObject
				svgString, maxX, maxY := svgObject.GenerateString()

				// Replace 100% width/height with exact pixel values to prevent the
				// SVG from stretching and looking "too big" in the browser.
				svgString = strings.Replace(svgString, `width="100%"`, fmt.Sprintf(`width="%f"`, maxX), 1)
				svgString = strings.Replace(svgString, `height="100%"`, fmt.Sprintf(`height="%f"`, maxY), 1)

				section := &ssg.Section{
					Name:    diagram.Name,
					IsImage: true,
					SvgImage: &ssg.SvgImage{
						Content: svgString,
					},
				}
				chapter.Sections = append(chapter.Sections, section)
			}
		}

		if len(lib.SubLibraries) > 0 {
			page := &ssg.Page{
				Name:           "SubLibraries",
				MardownContent: "### SubLibraries\n",
			}
			for _, l := range lib.SubLibraries {
				page.MardownContent += "\n- " + l.Name
			}
			chapter.Pages = append(chapter.Pages, page)
		}

		page := &ssg.Page{
			Name:           "XL files",
			MardownContent: "### XL files\n",
		}

		fmt.Println("exportWebsite: Generating Excel files...")
		excelBytes, err := stager.stage.SerializeStageAsBytes(false)
		if err != nil {
			log.Println("Error creating Excel export in memory:", err)
			fmt.Println("exportWebsite: Error creating Excel in memory:", err)
		} else {
			fmt.Printf("exportWebsite: Excel generated successfully. Bytes: %d\n", len(excelBytes))
			encodedXL := base64.StdEncoding.EncodeToString(excelBytes)
			dataURI := "data:application/vnd.openxmlformats-officedocument.spreadsheetml.sheet;base64," + encodedXL
			page.MardownContent += fmt.Sprintf("\n[Download %s.xlsx](%s)\n", lib.Name, dataURI)

			section := &ssg.Section{
				Name: "Embedded XL file",
			}
			page.Sections = append(page.Sections, section)
		}

		chapter.Pages = append(chapter.Pages, page)
	}

	content.LogoSVGFile = stager.GetRootLibrary().LogoSVGFile

	fmt.Println("exportWebsite: Staging SSG branch...")
	stager.ssgStage.StageBranch(&content)

	fmt.Println("exportWebsite: Committing SSG stage...")
	stager.ssgStage.Commit()

	fmt.Println("exportWebsite: Calling ssgStage.Generation(true)...")
	zipData, err := stager.ssgStage.Generation(true)
	if err != nil {
		log.Println(err)
		fmt.Println("exportWebsite: ERROR during SSG Generation:", err)
	}
	fmt.Printf("exportWebsite: Generation completed. zipData length: %d\n", len(zipData))

	fmt.Println("exportWebsite: Preparing download payload...")
	stager.loadStage.Reset()

	fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)
	fileToDownload.Base64EncodedContent = zipData

	fileToDownload.Name = "site.zip"

	fmt.Println("exportWebsite: Committing loadStage...")
	stager.loadStage.Commit()
	fmt.Println("exportWebsite: Website export process finished.")
}

func productToMD(p *Product, depth int) string {
	indent := strings.Repeat("  ", depth)
	md := fmt.Sprintf("%s- **%s**\n", indent, p.Name)
	if p.Description != "" {
		md += fmt.Sprintf("%s  - Description: %s\n", indent, p.Description)
	}
	if len(p.SubProducts) > 0 {
		md += fmt.Sprintf("%s  - SubProducts:\n", indent)
		for _, sub := range p.SubProducts {
			md += productToMD(sub, depth+2)
		}
	}
	return md
}

func flattenProducts(products []*Product) []*Product {
	var flat []*Product
	for _, p := range products {
		flat = append(flat, p)
		flat = append(flat, flattenProducts(p.SubProducts)...)
	}
	return flat
}

func flattenTasks(tasks []*Task) []*Task {
	var flat []*Task
	for _, t := range tasks {
		flat = append(flat, t)
		flat = append(flat, flattenTasks(t.SubTasks)...)
	}
	return flat
}

func taskToMD(t *Task, depth int) string {
	indent := strings.Repeat("  ", depth)
	md := fmt.Sprintf("%s- **%s**\n", indent, t.Name)
	if t.Description != "" {
		md += fmt.Sprintf("%s  - Description: %s\n", indent, t.Description)
	}
	if !t.Start.IsZero() || !t.End.IsZero() {
		md += fmt.Sprintf("%s  - Start: %s, End: %s\n", indent, t.Start.Format("2006-01-02"), t.End.Format("2006-01-02"))
	}
	if t.IsWithCompletion {
		md += fmt.Sprintf("%s  - Completion: %s\n", indent, string(t.Completion))
	}
	if len(t.Inputs) > 0 {
		var inputs []string
		for _, in := range t.Inputs {
			inputs = append(inputs, in.Name)
		}
		md += fmt.Sprintf("%s  - Inputs: %s\n", indent, strings.Join(inputs, ", "))
	}
	if len(t.Outputs) > 0 {
		var outputs []string
		for _, out := range t.Outputs {
			outputs = append(outputs, out.Name)
		}
		md += fmt.Sprintf("%s  - Outputs: %s\n", indent, strings.Join(outputs, ", "))
	}
	if len(t.TaskGroups) > 0 {
		var groups []string
		for _, g := range t.TaskGroups {
			groups = append(groups, g.Name)
		}
		md += fmt.Sprintf("%s  - TaskGroups: %s\n", indent, strings.Join(groups, ", "))
	}
	if len(t.resourceTasks) > 0 {
		var resources []string
		for _, rt := range t.resourceTasks {
			if rt.Resource == nil {
				continue
			}
			entry := rt.Resource.Name
			if label := rt.FormatLabel(); label != "" {
				entry += " (" + label + ")"
			}
			resources = append(resources, entry)
		}
		if len(resources) > 0 {
			md += fmt.Sprintf("%s  - Resources: %s\n", indent, strings.Join(resources, ", "))
		}
	}
	if len(t.SubTasks) > 0 {
		md += fmt.Sprintf("%s  - SubTasks:\n", indent)
		for _, sub := range t.SubTasks {
			md += taskToMD(sub, depth+2)
		}
	}
	return md
}

func resourceToMD(r *Resource, depth int) string {
	indent := strings.Repeat("  ", depth)
	md := fmt.Sprintf("%s- **%s**\n", indent, r.Name)
	if r.Description != "" {
		md += fmt.Sprintf("%s  - Description: %s\n", indent, r.Description)
	}
	if len(r.resourceTasks) > 0 {
		var tasks []string
		for _, rt := range r.resourceTasks {
			if rt.Task == nil {
				continue
			}
			entry := rt.Task.Name
			if label := rt.FormatLabel(); label != "" {
				entry += " (" + label + ")"
			}
			tasks = append(tasks, entry)
		}
		if len(tasks) > 0 {
			md += fmt.Sprintf("%s  - Tasks: %s\n", indent, strings.Join(tasks, ", "))
		}
	}
	if len(r.SubResources) > 0 {
		md += fmt.Sprintf("%s  - SubResources:\n", indent)
		for _, sub := range r.SubResources {
			md += resourceToMD(sub, depth+2)
		}
	}
	return md
}

func noteToMD(n *Note, depth int) string {
	indent := strings.Repeat("  ", depth)
	md := fmt.Sprintf("%s- **%s**\n", indent, n.Name)
	if len(n.Products) > 0 {
		var items []string
		for _, p := range n.Products {
			items = append(items, p.Name)
		}
		md += fmt.Sprintf("%s  - Products: %s\n", indent, strings.Join(items, ", "))
	}
	if len(n.Tasks) > 0 {
		var items []string
		for _, t := range n.Tasks {
			items = append(items, t.Name)
		}
		md += fmt.Sprintf("%s  - Tasks: %s\n", indent, strings.Join(items, ", "))
	}
	if len(n.Resources) > 0 {
		var items []string
		for _, r := range n.Resources {
			items = append(items, r.Name)
		}
		md += fmt.Sprintf("%s  - Resources: %s\n", indent, strings.Join(items, ", "))
	}
	return md
}
