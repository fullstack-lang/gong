package cmd

const PackageMainSquash = `//go:build !js

package main

import (
	"log"

	"{{PkgPathRoot}}/models"
	gong_runtime "github.com/fullstack-lang/gong/pkg/runtime"
	"github.com/spf13/cobra"
)

var squashCmd = &cobra.Command{
	Use:   "squash [dir_or_file]",
	Short: "Squash persistence directory or stage file, cleaning dangling links and tombstones",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		target := args[0]
		stage := models.NewStage("{{pkgname}}")
		if err := stage.ParseAstFile(target, true); err != nil {
			log.Fatalf("failed to parse stage target %s: %v", target, err)
		}
		if gong_runtime.IsDirectoryPath(target) {
			if err := stage.SquashDirectory(target, skipGoMod); err != nil {
				log.Fatalf("failed to squash stage directory %s: %v", target, err)
			}
		} else {
			stage.Clean()
			stage.MarshallFile(target, "main")
		}
		log.Printf("Successfully squashed %s", target)
	},
}

func init() {
	rootCmd.AddCommand(squashCmd)
	squashCmd.Flags().BoolVar(&skipGoMod, "skip-go-mod", false, "do not generate go.mod in directory persistence mode")
}
`
