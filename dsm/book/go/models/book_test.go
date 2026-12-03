package models

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
)

func TestStandaloneBookAndSSGWebsiteExport(t *testing.T) {
	stage := NewStage("book")
	book := SeedSampleBook(stage)

	mux := http.NewServeMux()
	stager := NewStager(mux, stage, nil)

	if len(book.Chapters) != 2 {
		t.Fatalf("expected 2 root chapters, got %d", len(book.Chapters))
	}
	if book.Chapters[0].GetComputedPrefix() != "1" || book.Chapters[1].GetComputedPrefix() != "2" {
		t.Fatalf("unexpected chapter prefixes: %q, %q", book.Chapters[0].GetComputedPrefix(), book.Chapters[1].GetComputedPrefix())
	}
	if len(book.Chapters[1].SubChapters) != 1 || book.Chapters[1].SubChapters[0].GetComputedPrefix() != "2.1" {
		t.Fatalf("expected sub-chapter prefix 2.1, got %+v", book.Chapters[1].SubChapters)
	}

	// Verify orphan shape cleanup
	orphan := (&ChapterShape{Name: "Orphan"}).Stage(stage)
	stage.Commit()
	if stage.IsStaged(orphan) {
		t.Fatalf("expected orphan ChapterShape to be unstaged by enforceShapeOrphans")
	}

	// Verify static website export via lib/ssg
	zipB64, err := stager.ExportWebsite()
	if err != nil {
		t.Fatalf("ExportWebsite failed: %v", err)
	}
	if zipB64 == "" {
		t.Fatalf("expected non-empty base64 zip archive from ExportWebsite")
	}
	rawZip, err := base64.StdEncoding.DecodeString(zipB64)
	if err != nil {
		t.Fatalf("decode zip base64: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		t.Fatalf("open exported zip: %v", err)
	}
	if len(zr.File) == 0 {
		t.Fatalf("expected exported website zip to contain generated HTML/static files")
	}

	foundIndex := false
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "index.html") {
			foundIndex = true
			break
		}
	}
	if !foundIndex {
		t.Fatalf("expected index.html inside exported static website zip")
	}
}
