//go:build !js

package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/fullstack-lang/gong/dsm/archimate/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/archimate/go/models"
)

//go:embed data/*
var dataFS embed.FS

func executeServer() {
	models.DataFS = &dataFS

	ext := strings.ToLower(filepath.Ext(unmarshallFromCode))
	isDirectXML := ext == ".archimate" || ext == ".xml"

	stageSrc := unmarshallFromCode
	commitDst := marshallOnCommit
	if isDirectXML {
		stageSrc = ""
		if strings.HasSuffix(strings.ToLower(commitDst), ".archimate") || strings.HasSuffix(strings.ToLower(commitDst), ".xml") {
			commitDst = ""
		}
	}

	stack := level1stack.NewLevel1Stack("archimate", stageSrc, commitDst, true, embeddedDiagrams, skipGoMod)

	if isDirectXML {
		raw, err := os.ReadFile(unmarshallFromCode)
		if err != nil {
			log.Fatalf("failed reading %s: %v", unmarshallFromCode, err)
		}
		if err := models.ImportArchimateXML(stack.Stage, raw); err != nil {
			log.Fatalf("failed importing ArchiMate XML %s: %v", unmarshallFromCode, err)
		}
	}

	stack.Probe.Refresh()

	models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
	)

	if isDirectXML {
		stack.Stage.Commit()
	}

	log.Println("Server ready serve on localhost:" + strconv.Itoa(port))
	err := stack.Run(":" + strconv.Itoa(port))
	if err != nil {
		log.Fatalln(err.Error())
	}
}
