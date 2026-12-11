// Package assistantengineer exposes the files that are compiled into the
// helper program: checklists, and document templates.
// Keeping them embedded means the program never needs to download anything.
package assistantengineer

import "embed"

// Checklists holds one JSON checklist per document phase.
//
//go:embed checklists/*.json
var Checklists embed.FS

// Templates holds the Markdown skeletons of the four documents.
//
//go:embed templates/*
var Templates embed.FS
