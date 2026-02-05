package detect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetect_MavenPriority(t *testing.T) {
	// pom.xml + build.gradle present → returns Maven (priority)
	dir := t.TempDir()
	touch(t, dir, "pom.xml")
	touch(t, dir, "build.gradle")

	got, err := Detect(dir)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if got != Maven {
		t.Errorf("Detect() = %v, want %v (Maven has priority)", got, Maven)
	}
}

func TestDetect_GradleKts(t *testing.T) {
	// only build.gradle.kts → Gradle
	dir := t.TempDir()
	touch(t, dir, "build.gradle.kts")

	got, err := Detect(dir)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if got != Gradle {
		t.Errorf("Detect() = %v, want %v", got, Gradle)
	}
}

func TestDetect_EmptyDir(t *testing.T) {
	// empty dir → ErrNoBuildSystem
	dir := t.TempDir()

	_, err := Detect(dir)
	if err != ErrNoBuildSystem {
		t.Errorf("Detect() error = %v, want %v", err, ErrNoBuildSystem)
	}
}

func TestFromString_CaseInsensitive(t *testing.T) {
	tests := []struct {
		input string
		want  BuildSystem
	}{
		{"maven", Maven},
		{"Maven", Maven},
		{"MAVEN", Maven},
		{"gradle", Gradle},
		{"Gradle", Gradle},
		{"npm", NPM},
		{"NPM", NPM},
		{"cargo", Cargo},
		{"Cargo", Cargo},
	}

	for _, tt := range tests {
		got, err := FromString(tt.input)
		if err != nil {
			t.Errorf("FromString(%q) error = %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("FromString(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestFromString_Unknown(t *testing.T) {
	_, err := FromString("unknown")
	if err == nil {
		t.Error("FromString(\"unknown\") should return error")
	}
}

func touch(t *testing.T, dir, name string) {
	t.Helper()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
}
