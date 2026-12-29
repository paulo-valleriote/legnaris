package contextdocs

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const DocumentSizeLimit int64 = 20 * 1024

var sizeExceptions = map[string]int64{
	"context/admin.md":        23169,
	"context/architecture.md": 24758,
	"context/auth.md":         25457,
	"context/platform.md":     27486,
	"context/product.md":      24920,
}

type SizeViolation struct {
	Path  string
	Size  int64
	Limit int64
	Stale bool
}

func (v SizeViolation) String() string {
	if v.Stale {
		return fmt.Sprintf("document %q is %d bytes, within the %d limit: remove its size exception.", v.Path, v.Size, DocumentSizeLimit)
	}
	return fmt.Sprintf("document %q is %d bytes, above its limit of %d: shorten it or split it by subject.", v.Path, v.Size, v.Limit)
}

func IsSizedDocument(file string) bool {
	if !IsMarkdownFile(file) {
		return false
	}
	return file == IndexPath || file == "DESIGN.md" ||
		strings.HasPrefix(file, ContextDirectory) || strings.HasPrefix(file, "docs/design/")
}

func CheckSizes(sizes map[string]int64) []SizeViolation {
	var violations []SizeViolation
	for _, path := range slices.Sorted(maps.Keys(sizes)) {
		if !IsSizedDocument(path) {
			continue
		}
		size := sizes[path]
		limit, excepted := sizeExceptions[path]
		switch {
		case excepted && size <= DocumentSizeLimit:
			violations = append(violations, SizeViolation{Path: path, Size: size, Limit: DocumentSizeLimit, Stale: true})
		case !excepted && size > DocumentSizeLimit:
			violations = append(violations, SizeViolation{Path: path, Size: size, Limit: DocumentSizeLimit})
		case excepted && size > limit:
			violations = append(violations, SizeViolation{Path: path, Size: size, Limit: limit})
		}
	}
	return violations
}
