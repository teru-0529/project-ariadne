package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
	Title  string `yaml:"title" json:"title"`
	PageID string `yaml:"pageId" json:"pageId"`
}

// FUNCTION: Load Navigation
func loadNavigation(path string) (Navigation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Navigation{}, err
	}

	var navigation Navigation
	if err := yaml.Unmarshal(data, &navigation); err != nil {
		return Navigation{}, err
	}

	return navigation, nil
}

// FUNCTION: Validate Navigation
func validateNavigation(navigation Navigation) error {
	if len(navigation.Groups) == 0 {
		return fmt.Errorf("navigation has no groups")
	}

	pageIDs := make(map[string]bool)

	for i, group := range navigation.Groups {
		if strings.TrimSpace(group.Title) == "" {
			return fmt.Errorf("group %d: title is empty", i+1)
		}

		if len(group.Pages) == 0 {
			return fmt.Errorf("group %q: no pages", group.Title)
		}

		for j, page := range group.Pages {
			if strings.TrimSpace(page.Title) == "" {
				return fmt.Errorf("group %q, page %d: title is empty", group.Title, j+1)
			}

			if strings.TrimSpace(page.PageID) == "" {
				return fmt.Errorf("group %q, page %q: pageId is empty", group.Title, page.Title)
			}

			if pageIDs[page.PageID] {
				return fmt.Errorf("group %q, page %q: duplicate pageId %q", group.Title, page.Title, page.PageID)
			}

			pageIDs[page.PageID] = true
		}
	}

	return nil
}

// FUNCTION: Write Navigation
func writeNavigation(path string, navigation Navigation) error {
	data, err := json.MarshalIndent(navigation, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
