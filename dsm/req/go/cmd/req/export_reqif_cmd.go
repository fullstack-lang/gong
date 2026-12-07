//go:build !js

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fullstack-lang/gong/dsm/req/go/models"
	"github.com/spf13/cobra"
)

var (
	exportReqIFOut           string
	exportReqIFRenderingConf string
	exportReqIFAsZip         bool

	exportReqIFZOut           string
	exportReqIFZRenderingConf string
)

func runExportReqIF(src, outPath, renderingConfFlag string, forceZip bool) {
	stage := models.NewStage("req")
	if err := stage.ParseAstFile(src, true); err != nil {
		fmt.Fprintf(os.Stderr, "failed loading %s: %v\n", src, err)
		os.Exit(1)
	}

	xmlBytes, confBytes, err := models.MarshalReqIFWithRenderingConf(stage)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed marshalling ReqIF bundle: %v\n", err)
		os.Exit(1)
	}

	asZip := forceZip || strings.EqualFold(filepath.Ext(outPath), ".reqifz")
	payload := xmlBytes
	if asZip {
		entryName := models.ExportBaseName(stage) + ".reqif"
		if outPath != "" && outPath != "-" {
			ext := filepath.Ext(outPath)
			base := strings.TrimSuffix(filepath.Base(outPath), ext)
			if strings.TrimSpace(base) != "" {
				entryName = base + ".reqif"
			}
		}
		payload, err = models.PackReqIFZArchive(entryName, xmlBytes)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed packing ReqIFZ archive: %v\n", err)
			os.Exit(1)
		}
	}

	if outPath == "" || outPath == "-" {
		_, _ = os.Stdout.Write(payload)
		if renderingConfFlag != "" && renderingConfFlag != "none" {
			if err := os.WriteFile(renderingConfFlag, confBytes, 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", renderingConfFlag, err)
				os.Exit(1)
			}
		}
		return
	}

	if err := os.WriteFile(outPath, payload, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", outPath, err)
		os.Exit(1)
	}

	confPath := renderingConfFlag
	if confPath == "" {
		confPath = models.ReqIFRenderingConfPath(outPath)
	}
	if confPath != "none" {
		if err := os.WriteFile(confPath, confBytes, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", confPath, err)
			os.Exit(1)
		}
		fmt.Printf("Exported %s (%d bytes) and %s (%d bytes)\n", outPath, len(payload), confPath, len(confBytes))
		return
	}

	fmt.Printf("Exported %s (%d bytes)\n", outPath, len(payload))
}

var exportReqIFCmd = &cobra.Command{
	Use:   "export-reqif [stage_file_or_dir]",
	Short: "Export a stage file or Multi-DSM persistence directory to OMG ReqIF 1.2 (.reqif or .reqifz) and app/reqif rendering configuration (-renderingConf.go)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runExportReqIF(args[0], exportReqIFOut, exportReqIFRenderingConf, exportReqIFAsZip)
	},
}

var exportReqIFZCmd = &cobra.Command{
	Use:   "export-reqifz [stage_file_or_dir]",
	Short: "Export a stage file or Multi-DSM persistence directory to an OMG ReqIF 1.2 ZIP archive (.reqifz) and app/reqif rendering configuration (-renderingConf.go)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runExportReqIF(args[0], exportReqIFZOut, exportReqIFZRenderingConf, true)
	},
}

func init() {
	rootCmd.AddCommand(exportReqIFCmd)
	exportReqIFCmd.Flags().StringVarP(&exportReqIFOut, "out", "o", "", "output .reqif or .reqifz file path (defaults to stdout)")
	exportReqIFCmd.Flags().BoolVarP(&exportReqIFAsZip, "reqifz", "z", false, "package output as an OMG ReqIF 1.2 .reqifz ZIP archive")
	exportReqIFCmd.Flags().StringVar(&exportReqIFRenderingConf, "rendering-conf", "", "output -renderingConf.go file path (defaults to <out>-renderingConf.go when -o is set; pass 'none' to skip)")

	rootCmd.AddCommand(exportReqIFZCmd)
	exportReqIFZCmd.Flags().StringVarP(&exportReqIFZOut, "out", "o", "", "output .reqifz file path (defaults to stdout)")
	exportReqIFZCmd.Flags().StringVar(&exportReqIFZRenderingConf, "rendering-conf", "", "output -renderingConf.go file path (defaults to <out>-renderingConf.go when -o is set; pass 'none' to skip)")
}
