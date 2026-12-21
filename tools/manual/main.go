package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// SECTION: Entry Point

// FUNCTION: Main
func main() {
	outputDir := "../../app/frontend/public/manual"

	// NOTE: Remove previously generated assets to prevent stale files from remaining.
	if err := os.RemoveAll(outputDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// NOTE: Generate content and collect page IDs and page links.
	pageIDs, pageLinks, err := buildContent(
		"../../manual/content",
		filepath.Join(outputDir, "content"),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("Content generated.")

	// NOTE: Load the navigation definition from YAML.
	navigation, err := loadNavigation("../../manual/navigation.yaml")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// NOTE: Validate the navigation structure and its references to generated content.
	if err := validateNavigation(navigation, pageIDs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// NOTE: Generate navigation JSON for the frontend.
	if err := writeNavigation(filepath.Join(outputDir, "navigation.json"), navigation); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("Navigation generated.")

	// NOTE: Validate page link targets against content and navigation.
	if err := validatePageLinks(pageLinks, pageIDs, navigation); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("Page links validated.")
}
