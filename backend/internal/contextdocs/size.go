package contextdocs

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const (
	DocumentSizeLimit int64 = 20 * 1024
	SizeAllowlistPath       = "context/size-allowlist.txt"
)

type SizeViolation struct {
	Path  string
	Size  int64
	Limit int64
}

func (v SizeViolation) String() string {
	switch {
	case v.Size > v.Limit:
		return fmt.Sprintf("document %q is %d bytes, above its limit of %d: shorten it or split it by subject.", v.Path, v.Size, v.Limit)
	case v.Size <= DocumentSizeLimit:
		return fmt.Sprintf("document %q is %d bytes, within the %d limit: remove it from %s.", v.Path, v.Size, DocumentSizeLimit, SizeAllowlistPath)
	default:
		return fmt.Sprintf("document %q shrank to %d bytes: lower its number in %s from %d.", v.Path, v.Size, SizeAllowlistPath, v.Limit)
	}
}

func IsSizedDocument(file string) bool {
	if !IsMarkdownFile(file) {
		return false
	}
	return file == IndexPath || file == "DESIGN.md" ||
		strings.HasPrefix(file, ContextDirectory) || strings.HasPrefix(file, "docs/design/")
}

func ParseSizeAllowlist(data []byte) (map[string]int64, error) {
	exceptions := make(map[string]int64)
	for index, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("line %d: want \"<path> <bytes>\"", index+1)
		}
		if !IsSizedDocument(fields[0]) {
			return nil, fmt.Errorf("line %d: %q is not a size-limited document", index+1, fields[0])
		}
		if _, ok := exceptions[fields[0]]; ok {
			return nil, fmt.Errorf("line %d: %q is listed twice", index+1, fields[0])
		}
		size, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || size <= DocumentSizeLimit {
			return nil, fmt.Errorf("line %d: size must be a number above %d", index+1, DocumentSizeLimit)
		}
		exceptions[fields[0]] = size
	}
	return exceptions, nil
}

func CheckSizes(sizes, exceptions map[string]int64) []SizeViolation {
	var violations []SizeViolation
	for _, path := range slices.Sorted(maps.Keys(sizes)) {
		if !IsSizedDocument(path) {
			continue
		}
		size := sizes[path]
		limit, excepted := exceptions[path]
		if !excepted {
			limit = DocumentSizeLimit
		}
		if size > limit || (excepted && size < limit) {
			violations = append(violations, SizeViolation{Path: path, Size: size, Limit: limit})
		}
	}
	return violations
}
