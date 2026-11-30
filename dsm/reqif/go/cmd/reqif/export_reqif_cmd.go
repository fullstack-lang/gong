//go:build !js

package main

import (
	"fmt"
	"os"

	"github.com/fullstack-lang/gong/dsm/reqif/go/models"
	"github.com/spf13/cobra"
)

var exportReqIFOut string

var exportReqIFCmd = &cobra.Command{
	Use:   "export-reqif [stage_file_or_dir]",
	Short: "Export a stage file or Multi-DSM persistence directory to OMG ReqIF 1.2 XML (.reqif)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		src := args[0]
		stage := models.NewStage("reqif")
		if err := stage.ParseAstFile(src, true); err != nil {
			fmt.Fprintf(os.Stderr, "failed loading %s: %v\n", src, err)
			os.Exit(1)
		}
		xmlBytes, err := models.MarshalReqIFXML(stage)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed marshalling ReqIF XML: %v\n", err)
			os.Exit(1)
		}
		if exportReqIFOut == "" || exportReqIFOut == "-" {
			_, _ = os.Stdout.Write(xmlBytes)
			return
		}
		if err := os.WriteFile(exportReqIFOut, xmlBytes, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", exportReqIFOut, err)
			os.Exit(1)
		}
		fmt.Printf("Exported %s (%d bytes)\n", exportReqIFOut, len(xmlBytes))
	},
}

func init() {
	rootCmd.AddCommand(exportReqIFCmd)
	exportReqIFCmd.Flags().StringVarP(&exportReqIFOut, "out", "o", "", "output .reqif file path (defaults to stdout)")
}
