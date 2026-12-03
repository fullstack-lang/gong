//go:build !js

package main

import (
	"embed"
	"log"
	"strconv"

	"github.com/fullstack-lang/gong/dsm/mmp/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/mmp/go/models"
)

//go:embed data/*.go
var dataFS embed.FS

func executeServer() {
	models.DataFS = &dataFS
	stack := level1stack.NewLevel1Stack("mmp", unmarshallFromCode, marshallOnCommit, true, embeddedDiagrams, skipGoMod)
	stack.Probe.Refresh()

	models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
	)

	log.Println("Server ready serve on localhost:" + strconv.Itoa(port))
	err := stack.Run(":" + strconv.Itoa(port))
	if err != nil {
		log.Fatalln(err.Error())
	}
}
