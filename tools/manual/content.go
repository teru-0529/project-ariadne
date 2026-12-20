package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	alert "github.com/yuin/goldmark-alert"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
)

// SECTION: Content

// TYPE:
type PageLink struct {
	SourcePageID string
	TargetPageID string
}

// FUNCTION: Build Content
func buildContent(sourceDir string, outputDir string) ([]string, []PageLink, error) {
	// NOTE: Discover content pages in the source directory.
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		return nil, nil, err
	}

	// NOTE: Initialize the Markdown parser and HTML renderer with GFM and alert support.
	p := parser.New(
		parser.WithExtensions(
			extension.NewGFMParser(),
			alert.NewParser(alert.WithAlertKinds("NOTE", "WARNING")),
		),
	)

	r := html.New(
		html.WithExtensions(
			extension.NewGFMHTMLRenderer(),
			alert.NewHTMLRenderer(),
		),
	)

	var pageIDs []string
	var pageLinks []PageLink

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
			return nil, nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		// NOTE: Parse Markdown into an AST and render it as HTML.
		doc := p.Parse(data)

		// NOTE: Rewrite image paths for the generated manual content.
		if err := rewriteImagePaths(doc, data, pageID, filepath.Join(sourceDir, pageID)); err != nil {
			return nil, nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		// NOTE: Rewrite page links and collect references for subsequent validation.
		links, err := rewritePageLinks(doc, data, pageID)
		if err != nil {
			return nil, nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		pageLinks = append(pageLinks, links...)

		// NOTE: Identify ordered lists associated with images.
		if err := markImageDescriptions(doc); err != nil {
			return nil, nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		// NOTE: Localize alert titles for the manual.
		if err := localizeAlertTitles(doc, data); err != nil {
			return nil, nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		var buf bytes.Buffer
		if err := r.Render(&buf, data, doc); err != nil {
			return nil, nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		// NOTE: Preserve the page directory structure in the generated assets.
		pageDir := filepath.Join(outputDir, pageID)
		if err := os.MkdirAll(pageDir, 0755); err != nil {
			return nil, nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		outputPath := filepath.Join(pageDir, "index.html")
		if err := os.WriteFile(outputPath, buf.Bytes(), 0644); err != nil {
			return nil, nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		// NOTE: Copy page images while preserving the directory structure.
		if err := copyImages(
			filepath.Join(sourceDir, pageID, "images"),
			filepath.Join(pageDir, "images"),
		); err != nil {
			return nil, nil, fmt.Errorf("page %q: %w", pageID, err)
		}

		// NOTE: Collect successfully generated page IDs for subsequent validation.
		pageIDs = append(pageIDs, pageID)
	}

	return pageIDs, pageLinks, nil
}

// FUNCTION: Validate Page Links
func validatePageLinks(pageLinks []PageLink, contentPageIDs []string, navigation Navigation) error {
	// NOTE: Collect page IDs registered in the navigation.
	navigationPageIDs := make(map[string]bool)

	for _, group := range navigation.Groups {
		for _, page := range group.Pages {
			navigationPageIDs[page.PageID] = true
		}
	}

	for _, link := range pageLinks {
		// NOTE: Require generated content for every link target.
		if !slices.Contains(contentPageIDs, link.TargetPageID) {
			return fmt.Errorf("page %q: link target %q not found in content", link.SourcePageID, link.TargetPageID)
		}

		// NOTE: Require every link target to be registered in the navigation.
		if !navigationPageIDs[link.TargetPageID] {
			return fmt.Errorf("page %q: link target %q not found in navigation", link.SourcePageID, link.TargetPageID)
		}
	}

	return nil
}

// FUNCTION: Rewrite Image Paths
func rewriteImagePaths(doc ast.Node, source []byte, pageID string, sourcePageDir string) error {
	return ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		image, ok := node.(*ast.Image)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}

		// NOTE: Resolve the image path relative to the generated page directory.
		destination := image.Destination.Value(source)
		// NOTE: Require the referenced source image to exist as a regular file.
		info, err := os.Stat(filepath.Join(sourcePageDir, filepath.FromSlash(destination)))
		if err != nil {
			return ast.WalkStop, fmt.Errorf("image %q: %w", destination, err)
		}
		if !info.Mode().IsRegular() {
			return ast.WalkStop, fmt.Errorf("image %q is not a regular file", destination)
		}

		imagePath := "/manual/content/" + pageID + "/" + destination

		image.Destination = text.NewSingleLineValueFromString(imagePath, nil)

		return ast.WalkContinue, nil
	})
}

// FUNCTION: Rewrite Page Links
func rewritePageLinks(doc ast.Node, source []byte, pageID string) ([]PageLink, error) {
	var pageLinks []PageLink

	err := ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		link, ok := node.(*ast.Link)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}

		targetPageID := link.Destination.Value(source)

		pageLinks = append(pageLinks, PageLink{
			SourcePageID: pageID,
			TargetPageID: targetPageID,
		})

		linkPath := "/manual/content/" + targetPageID + "/index.html"
		link.Destination = text.NewSingleLineValueFromString(linkPath, nil)

		return ast.WalkContinue, nil
	})

	return pageLinks, err
}

// FUNCTION: Mark Image Descriptions
func markImageDescriptions(doc ast.Node) error {
	return ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		paragraph, ok := node.(*ast.Paragraph)
		if !entering || !ok || paragraph.ChildCount() != 1 {
			return ast.WalkContinue, nil
		}

		// NOTE: Identify paragraphs containing only an image.
		if _, ok := paragraph.FirstChild().(*ast.Image); !ok {
			return ast.WalkContinue, nil
		}

		// NOTE: Treat an immediately following ordered list as an image description.
		list, ok := paragraph.NextSibling().(*ast.List)
		if !ok || !list.IsOrdered() {
			return ast.WalkContinue, nil
		}

		list.SetAttribute("class", text.NewMultiLineValueFromString("image-description", nil))

		return ast.WalkContinue, nil
	})
}

// FUNCTION: Localize Alert Titles
func localizeAlertTitles(doc ast.Node, source []byte) error {
	return ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		alertNode, ok := node.(*alert.Alert)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}

		// NOTE: Assign Japanese titles according to the alert kind.
		switch strings.ToUpper(alertNode.AlertKind.Value(source)) {
		case "NOTE":
			alertNode.Title = text.NewSingleLineValueFromString("補足", nil)
		case "WARNING":
			alertNode.Title = text.NewSingleLineValueFromString("注意", nil)
		}

		return ast.WalkContinue, nil
	})
}

// FUNCTION: Copy Images
func copyImages(sourceDir string, outputDir string) error {
	// NOTE: Pages without images do not require an image directory.
	if _, err := os.Stat(sourceDir); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	// NOTE: Preserve the source directory structure in the generated assets.
	return os.CopyFS(outputDir, os.DirFS(sourceDir))
}
