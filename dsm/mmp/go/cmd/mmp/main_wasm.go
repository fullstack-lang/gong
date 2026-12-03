//go:build js && wasm

package main

import (
	"embed"
	"log"

	"github.com/fullstack-lang/gong/dsm/mmp/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/mmp/go/models"
	"github.com/fullstack-lang/gong/lib/wasmregistry"
)

//go:embed data/*.go
var dataFS embed.FS

func main() {
	log.SetOutput(&wasmregistry.ConsoleWriter{})
	log.SetPrefix("mmp: ")
	log.SetFlags(log.Lmicroseconds)

	log.Println("Initializing mmp WASM Backend...")

	unmarshallFromCode := ""
	marshallOnCommit := ""
	embeddedDiagrams := true

	models.DataFS = &dataFS
	stack := level1stack.NewLevel1StackDelta("mmp", unmarshallFromCode, marshallOnCommit, true, embeddedDiagrams, true)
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
