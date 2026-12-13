//go:build js && wasm

package models

import (
	"context"
	"errors"
)

func CompileFlowerPotBriefPDF(_ context.Context, _ *PlantAbstract, _ string, _ FlowerPotBriefImages) ([]byte, error) {
	return nil, errors.New("PDF brief generation requires local desktop mode")
}
