package oscal

import (
	"errors"
	"io/fs"
	"os"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// readFile reads the file at path. A path that the platform reports as missing gives a not-found error [ERR-006]. Each
// other failure gives a read error [ERR-012]. The message of both errors names the path. The file-path parse operations
// call readFile.
func readFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, oscalerr.NewNotFound(path, err)
		}
		return nil, oscalerr.NewReadError(path, err)
	}
	return data, nil
}
