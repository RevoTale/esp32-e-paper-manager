package flashpackage

import (
	"fmt"
	"os"
	"path/filepath"
)

// ReadDirectory accepts Finder-extracted packages. Only the four named release
// files participate; metadata such as .DS_Store never reaches the flasher.
func ReadDirectory(dir string) ([]Segment, error) {
	segments := make([]Segment, 0, len(layout))
	for _, spec := range layout {
		name := filepath.Join(dir, spec.name)
		info, err := os.Lstat(name)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("expected a regular file: %s", spec.name)
		}
		data, err := readBinary(dir, spec)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", spec.name, err)
		}
		segments = append(segments, Segment{spec.name, spec.offset, data})
	}
	return segments, nil
}
