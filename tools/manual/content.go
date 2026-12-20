package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

// SECTION: Content

// FUNCTION: Build Content
func buildContent(sourceDir string, outputDir string) ([]string, error) {
	// NOTE: Discover content pages in the source directory.
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		return nil, err
	}

	// NOTE: Initialize the Markdown parser and HTML renderer with GFM support.
	p := parser.New(
		parser.WithExtensions(extension.NewGFMParser()),
	)

	r := html.New(
		html.WithExtensions(extension.NewGFMHTMLRenderer()),
	)

	var pageIDs []string

	for _, entry := range entries {
		// NOTE: Treat only direct child directories as content pages.
		if !entry.IsDir() {
			continue
		}

		pageID := entry.Name()

		// NOTE: Load the Markdown source for the page.
		sourcePath := filepath.Join(sourceDir, pageID, "index.md")
		data, err := os.ReadFile(sourcePath)
		if err != nil {
			return nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		// NOTE: Parse Markdown into an AST and render it as HTML.
		doc := p.Parse(data)

		var buf bytes.Buffer
		if err := r.Render(&buf, data, doc); err != nil {
			return nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		// NOTE: Preserve the page directory structure in the generated assets.
		pageDir := filepath.Join(outputDir, pageID)
		if err := os.MkdirAll(pageDir, 0755); err != nil {
			return nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		outputPath := filepath.Join(pageDir, "index.html")
		if err := os.WriteFile(outputPath, buf.Bytes(), 0644); err != nil {
			return nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		// NOTE: Collect successfully generated page IDs for subsequent validation.
		pageIDs = append(pageIDs, pageID)
	}

	return pageIDs, nil
}
