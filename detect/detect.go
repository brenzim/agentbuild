package detect

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// BuildSystem represents a supported build system
type BuildSystem string

const (
	Maven  BuildSystem = "maven"
	Gradle BuildSystem = "gradle"
	NPM    BuildSystem = "npm"
	Cargo  BuildSystem = "cargo"
)

// ErrNoBuildSystem is returned when no build system can be detected
var ErrNoBuildSystem = fmt.Errorf("no build system detected")

// markers maps build system indicators to their BuildSystem type
// Order matters: first match wins
var markers = []struct {
	files  []string
	system BuildSystem
}{
	{[]string{"pom.xml"}, Maven},
	{[]string{"build.gradle", "build.gradle.kts"}, Gradle},
	{[]string{"package.json"}, NPM},
	{[]string{"Cargo.toml"}, Cargo},
}

// Detect examines the given directory for build system markers
// and returns the detected BuildSystem. Returns ErrNoBuildSystem
// if no recognized build system is found.
func Detect(dir string) (BuildSystem, error) {
	for _, marker := range markers {
		for _, file := range marker.files {
			path := filepath.Join(dir, file)
			if _, err := os.Stat(path); err == nil {
				return marker.system, nil
			}
		}
	}
	return "", ErrNoBuildSystem
}

// FromString converts a string to a BuildSystem, returning an error
// if the string doesn't match a known build system. Case-insensitive.
func FromString(s string) (BuildSystem, error) {
	switch strings.ToLower(s) {
	case "maven":
		return Maven, nil
	case "gradle":
		return Gradle, nil
	case "npm":
		return NPM, nil
	case "cargo":
		return Cargo, nil
	default:
		return "", fmt.Errorf("unknown build system: %s", s)
	}
}

// String returns the string representation of the BuildSystem
func (b BuildSystem) String() string {
	return string(b)
}
