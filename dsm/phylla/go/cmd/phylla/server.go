//go:build !js

package main

import (
	"embed"
	"log"
	"strconv"

	"github.com/fullstack-lang/gong/dsm/phylla/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs_clock "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/clock"
	threejs_clocklegacy "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/clocklegacy"
	threejs_gallery "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/gallery"
	threejs_lowtable "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/lowtable"
	threejs_mirror "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/mirror"
	threejs_plant "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/plant"
	threejs_sofa "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/sofa"
	threejs_stool "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/stool"
	threejs_vase "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/vase"
)

//go:embed data/*
var dataFS embed.FS

func executeServer() {

	// setup
	models.DataFS = &dataFS
	// - model level1 stack with its probe
	// - unmarshall/marshall go file with stage data
	stack := level1stack.NewLevel1StackDelta("phylla", unmarshallFromCode, marshallOnCommit, true, embeddedDiagrams, true, skipGoMod)

	// refresh the probe, therefore we can see what has been unmarshalled
	stack.Probe.Refresh()

	// initiates the UX loop
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
		marshallOnCommit,
		threejs_vase.NewThreeJSStageUpdater(),
		threejs_stool.NewStool3DStageUpdater(),
		threejs_clock.NewClock3DStageUpdater(),
		threejs_plant.NewPlant3DStageUpdater(),
	)
	stager.SetClockLegacy3DUpdater(threejs_clocklegacy.NewClockLegacy3DStageUpdater())
	stager.SetMirror3DUpdater(threejs_mirror.NewMirror3DStageUpdater())
	stager.SetTable3DUpdater(threejs_lowtable.NewTable3DStageUpdater())
	stager.SetSofa3DUpdater(threejs_sofa.NewSofa3DStageUpdater())
	stager.SetGalleryExporter(threejs_gallery.NewGalleryExporter())

	log.Println("Server ready serve on localhost:" + strconv.Itoa(port))
	err := stack.Run(":" + strconv.Itoa(port))
	if err != nil {
		log.Fatalln(err.Error())
	}
}
