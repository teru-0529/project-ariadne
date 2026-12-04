//go:build !production

package appbase

import (
	"fmt"
	"os"
	"path/filepath"
)

// SECTION: Environment

// CONSTANT:
const environment = "Dev"

// FUNCTION: Resolve User Area Path
func resolveUserAreaPath() (string, error) {
	path := os.Getenv("ARIADNE_DEV_USER_AREA")
	if path == "" {
		return "", fmt.Errorf("環境変数ARIADNE_DEV_USER_AREAが設定されていません。")
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("環境変数ARIADNE_DEV_USER_AREAに絶対パスが設定されていません。")
	}

	return path, nil
}
