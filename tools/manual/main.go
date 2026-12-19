package main

import (
	"fmt"
	"os"
)

// SECTION: Entry Point

// FUNCTION: Main
func main() {
	navigation, err := loadNavigation("../../manual/navigation.yaml")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := validateNavigation(navigation); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := writeNavigation("../../app/frontend/public/manual/navigation.json", navigation); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("Navigation generated.")
}
