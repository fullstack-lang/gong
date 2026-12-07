//go:build !js

package main

import (
	"fmt"
	"os"

	"github.com/fullstack-lang/gong/dsm/req/go/models"
	"github.com/spf13/cobra"
)

var (
	exportReqIFOut           string
	exportReqIFRenderingConf string
)

var exportReqIFCmd = &cobra.Command{
	Use:   "export-reqif [stage_file_or_dir]",
	Short: "Export a stage file or Multi-DSM persistence directory to OMG ReqIF 1.2 XML (.reqif) and app/reqif rendering configuration (-renderingConf.go)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		src := args[0]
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
		if exportReqIFOut == "" || exportReqIFOut == "-" {
			_, _ = os.Stdout.Write(xmlBytes)
			if exportReqIFRenderingConf != "" && exportReqIFRenderingConf != "none" {
				if err := os.WriteFile(exportReqIFRenderingConf, confBytes, 0o644); err != nil {
					fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", exportReqIFRenderingConf, err)
					os.Exit(1)
				}
			}
			return
		}
		if err := os.WriteFile(exportReqIFOut, xmlBytes, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", exportReqIFOut, err)
			os.Exit(1)
		}

		confPath := exportReqIFRenderingConf
		if confPath == "" {
			confPath = models.ReqIFRenderingConfPath(exportReqIFOut)
		}
		if confPath != "none" {
			if err := os.WriteFile(confPath, confBytes, 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", confPath, err)
				os.Exit(1)
			}
			fmt.Printf("Exported %s (%d bytes) and %s (%d bytes)\n", exportReqIFOut, len(xmlBytes), confPath, len(confBytes))
			return
		}

		fmt.Printf("Exported %s (%d bytes)\n", exportReqIFOut, len(xmlBytes))
	},
}

func init() {
	rootCmd.AddCommand(exportReqIFCmd)
	exportReqIFCmd.Flags().StringVarP(&exportReqIFOut, "out", "o", "", "output .reqif file path (defaults to stdout)")
	exportReqIFCmd.Flags().StringVar(&exportReqIFRenderingConf, "rendering-conf", "", "output -renderingConf.go file path (defaults to <out>-renderingConf.go when -o is set; pass 'none' to skip)")
}
