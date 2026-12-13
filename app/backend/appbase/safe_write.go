package appbase

import (
	"fmt"
	"os"
	"path/filepath"
)

// SECTION: Safe Write

// FUNCTION: Public Function
func SafeWrite(path string, data []byte) error {
	temp, err := os.CreateTemp(
		filepath.Dir(path),
		"."+filepath.Base(path)+"-*.tmp",
	)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWriteFailure, err)
	}
	defer os.Remove(temp.Name())

	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return fmt.Errorf("%w: %w", ErrWriteFailure, err)
	}

	if err := temp.Close(); err != nil {
		return fmt.Errorf("%w: %w", ErrWriteFailure, err)
	}

	if err := os.Rename(temp.Name(), path); err != nil {
		return fmt.Errorf("%w: %w", ErrWriteFailure, err)
	}

	return nil
}
