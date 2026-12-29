package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// SECTION: Navigation

// TYPE:
type Navigation struct {
	Groups []NavigationGroup `yaml:"groups" json:"groups"`
}

// TYPE:
type NavigationGroup struct {
	Title string           `yaml:"title" json:"title"`
	Pages []NavigationPage `yaml:"pages" json:"pages"`
}

// TYPE:
type NavigationPage struct {
	Title        string `yaml:"title" json:"title"`
	PageID       string `yaml:"pageId" json:"pageId"`
	HistoryTitle string `yaml:"historyTitle,omitempty" json:"historyTitle,omitempty"`
}

// FUNCTION: Load Navigation
func loadNavigation(path string) (Navigation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Navigation{}, err
	}

	// NOTE: Decode the YAML definition while preserving the group and page order.
	var navigation Navigation
	if err := yaml.Unmarshal(data, &navigation); err != nil {
		return Navigation{}, err
	}

	return navigation, nil
}

// FUNCTION: Validate Navigation
func validateNavigation(navigation Navigation, contentPageIDs []string) error {
	// NOTE: Require at least one navigation group.
	if len(navigation.Groups) == 0 {
		return fmt.Errorf("navigation has no groups")
	}

	// NOTE: Track page IDs across all groups to ensure global uniqueness.
	pageIDs := make(map[string]bool)

	for i, group := range navigation.Groups {
		// NOTE: Require a group title and at least one child page.
		if strings.TrimSpace(group.Title) == "" {
			return fmt.Errorf("group %d: title is empty", i+1)
		}

		if len(group.Pages) == 0 {
			return fmt.Errorf("group %q: no pages", group.Title)
		}

		for j, page := range group.Pages {
			// NOTE: Validate the required page properties.
			if strings.TrimSpace(page.Title) == "" {
				return fmt.Errorf("group %q, page %d: title is empty", group.Title, j+1)
			}

			if strings.TrimSpace(page.PageID) == "" {
				return fmt.Errorf("group %q, page %q: pageId is empty", group.Title, page.Title)
			}

			// NOTE: Reject duplicate page IDs regardless of their group.
			if pageIDs[page.PageID] {
				return fmt.Errorf("group %q, page %q: duplicate pageId %q", group.Title, page.Title, page.PageID)
			}

			// NOTE: Require generated content for every navigation page.
			if !slices.Contains(contentPageIDs, page.PageID) {
				return fmt.Errorf("group %q, page %q: content not found for pageId %q", group.Title, page.Title, page.PageID)
			}

			pageIDs[page.PageID] = true
		}
	}

	return nil
}

// FUNCTION: Write Navigation
func writeNavigation(path string, navigation Navigation) error {
	// NOTE: Convert the navigation definition to formatted JSON for the frontend.
	data, err := json.MarshalIndent(navigation, "", "  ")
	if err != nil {
		return err
	}

	// NOTE: Ensure the output directory exists before writing the generated file.
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
