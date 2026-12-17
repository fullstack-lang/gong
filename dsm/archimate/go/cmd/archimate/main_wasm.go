//go:build js && wasm

package main

import (
	"embed"
	"log"

	"github.com/fullstack-lang/gong/dsm/archimate/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/archimate/go/models"
	"github.com/fullstack-lang/gong/lib/wasmregistry"
)

//go:embed data/*
var dataFS embed.FS

func main() {
	log.SetOutput(&wasmregistry.ConsoleWriter{})
	log.SetPrefix("archimate: ")
	log.SetFlags(log.Lmicroseconds)

	log.Println("Initializing archimate WASM Backend...")

	unmarshallFromCode := ""
	marshallOnCommit := ""
	embeddedDiagrams := true

	models.DataFS = &dataFS

	stack := level1stack.NewLevel1StackDelta("archimate", unmarshallFromCode, marshallOnCommit, true, embeddedDiagrams, true)
	stack.Stage.SetGongMarshallingMode(models.GongMarshallingAppendCommit)
	stack.Stage.SetIsWithGenesisCommit(true)

	stack.Probe.Refresh()

	models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
	)

	wasmregistry.SetupWasmHooks(stack.R)

	select {}
}
