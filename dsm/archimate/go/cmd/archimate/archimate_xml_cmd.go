//go:build !js

package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/fullstack-lang/gong/dsm/archimate/go/models"
	"github.com/spf13/cobra"
)

var (
	importXMLOut      string
	exportArchiOut    string
	exportExchangeOut string
)

func loadStageFromGoOrXML(src string) (*models.Stage, error) {
	stage := models.NewStage("archimate")
	ext := strings.ToLower(filepath.Ext(src))
	if ext == ".archimate" || ext == ".xml" {
		raw, err := os.ReadFile(src)
		if err != nil {
			return nil, fmt.Errorf("failed reading %s: %w", src, err)
		}
		if err := models.ImportArchimateXML(stage, raw); err != nil {
			return nil, fmt.Errorf("failed importing %s: %w", src, err)
		}
		return stage, nil
	}
	if err := stage.ParseAstFile(src, true); err != nil {
		return nil, fmt.Errorf("failed parsing Go stage %s: %w", src, err)
	}
	return stage, nil
}

var importXMLCmd = &cobra.Command{
	Use:   "import-xml [input.archimate|input.xml]",
	Short: "Import an Archi (.archimate) or Open Group ArchiMate 3.x Exchange (.xml) file into a Gong Go stage file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		src := args[0]
		raw, err := os.ReadFile(src)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed reading %s: %v\n", src, err)
			os.Exit(1)
		}
		stage := models.NewStage("archimate")
		if err := models.ImportArchimateXML(stage, raw); err != nil {
			fmt.Fprintf(os.Stderr, "failed importing %s: %v\n", src, err)
			os.Exit(1)
		}
		// Run semantic normalization via a headless Stager
		mux := http.NewServeMux()
		_ = models.NewStager(mux, stage, nil)

		outPath := importXMLOut
		if outPath == "" {
			ext := filepath.Ext(src)
			base := strings.TrimSuffix(filepath.Base(src), ext)
			outPath = base + ".go"
		}
		stage.Clean()
		stage.MarshallFile(outPath, "main")
		fmt.Printf("Imported %s -> %s (%d elements, %d relationships, %d views)\n",
			src, outPath,
			len(stage.GetInstancesByOrder[*models.ArchimateElement]()),
			len(stage.GetInstancesByOrder[*models.Relationship]()),
			len(stage.GetInstancesByOrder[*models.Diagram]()),
		)
	},
}

var exportArchiCmd = &cobra.Command{
	Use:   "export-archi [stage.go|input.xml]",
	Short: "Export a stage file (or Exchange XML) to Archi native XML (.archimate)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		stage, err := loadStageFromGoOrXML(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		payload, err := models.MarshalArchiNativeXML(stage)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed marshalling Archi XML: %v\n", err)
			os.Exit(1)
		}
		if exportArchiOut == "" || exportArchiOut == "-" {
			_, _ = os.Stdout.Write(payload)
			return
		}
		if err := os.WriteFile(exportArchiOut, payload, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", exportArchiOut, err)
			os.Exit(1)
		}
		fmt.Printf("Exported %s (%d bytes)\n", exportArchiOut, len(payload))
	},
}

var exportExchangeCmd = &cobra.Command{
	Use:   "export-exchange [stage.go|input.archimate]",
	Short: "Export a stage file (or Archi .archimate file) to Open Group ArchiMate 3.x Model Exchange XML (.xml)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		stage, err := loadStageFromGoOrXML(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		payload, err := models.MarshalOpenExchangeXML(stage)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed marshalling Open Exchange XML: %v\n", err)
			os.Exit(1)
		}
		if exportExchangeOut == "" || exportExchangeOut == "-" {
			_, _ = os.Stdout.Write(payload)
			return
		}
		if err := os.WriteFile(exportExchangeOut, payload, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", exportExchangeOut, err)
			os.Exit(1)
		}
		fmt.Printf("Exported %s (%d bytes)\n", exportExchangeOut, len(payload))
	},
}

func init() {
	rootCmd.AddCommand(importXMLCmd)
	importXMLCmd.Flags().StringVarP(&importXMLOut, "out", "o", "", "output Go stage file path (defaults to <input_stem>.go)")

	rootCmd.AddCommand(exportArchiCmd)
	exportArchiCmd.Flags().StringVarP(&exportArchiOut, "out", "o", "", "output .archimate file path (defaults to stdout)")

	rootCmd.AddCommand(exportExchangeCmd)
	exportExchangeCmd.Flags().StringVarP(&exportExchangeOut, "out", "o", "", "output Open Exchange .xml file path (defaults to stdout)")
}
