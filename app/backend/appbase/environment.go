//go:build production

package appbase

import (
	"fmt"
	"os"
	"path/filepath"
)

// SECTION: Environment

// CONSTANT:
const environment = "Production"

// FUNCTION: Resolve User Area Path
func resolveUserAreaPath() (string, error) {
	path := os.Getenv("LOCALAPPDATA")
	if path == "" {
		return "", fmt.Errorf("環境変数LOCALAPPDATAが設定されていません。")
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("環境変数LOCALAPPDATAに絶対パスが設定されていません。")
	}

	return filepath.Join(path, "ARIADNE"), nil
}
