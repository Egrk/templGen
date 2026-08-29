package analyzer

import (
	"os"
	"path/filepath"
	"testing"
)

func createTempProject(t *testing.T, withGoMod bool) (string, func()) {
	tempDir := t.TempDir()

	if withGoMod {
		goModPath := filepath.Join(tempDir, "go.mod")
		err := os.WriteFile(goModPath, []byte("module testproject\n"), 0644)
		if err != nil {
			t.Fatalf("failed to create go.mod: %v", err)
		}
	}

	cleanup := func() {
		os.RemoveAll(tempDir)
	}

	return tempDir, cleanup
}

func createDirs(t *testing.T, basePath string, dirs ...string) {
	for _, dir := range dirs {
		fullPath := filepath.Join(basePath, dir)
		err := os.MkdirAll(fullPath, 0755)
		if err != nil {
			t.Fatalf("failed to create directory %s: %v", fullPath, err)
		}
	}
}

func TestNewAnalyzer_Success(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	if analyzer == nil {
		t.Error("analyzer should not be nil")
	}

	if analyzer.ProjectName != "testproject" {
		t.Errorf("expected project name 'testproject', got %q", analyzer.ProjectName)
	}

	if analyzer.ProjectPath[len(analyzer.ProjectPath)-1] != '/' {
		t.Error("project path should end with /")
	}
}

func TestNewAnalyzer_NoGoMod(t *testing.T) {
	tempDir, cleanup := createTempProject(t, false)
	defer cleanup()

	_, err := NewAnalyzer(tempDir)
	if err == nil {
		t.Error("expected error when go.mod does not exist")
	}
}

func TestNewAnalyzer_TrailingSlash(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	tempDirWithSlash := tempDir + "/"

	analyzer, err := NewAnalyzer(tempDirWithSlash)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	if analyzer.ProjectPath[len(analyzer.ProjectPath)-1] != '/' {
		t.Error("project path should end with /")
	}
	if len(analyzer.ProjectPath) >= 2 && analyzer.ProjectPath[len(analyzer.ProjectPath)-2:] == "//" {
		t.Error("project path should not have double trailing slash")
	}
}

func TestSetStructure_Success(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	createDirs(t, tempDir, "models", "controllers", "services", "repos", "mappers")

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	structure := Structure{
		Model:      "models",
		Controller: "controllers",
		Service:    "services",
		Repo:       "repos",
		Mapper:     "mappers",
	}

	err = analyzer.SetStructure(structure)
	if err != nil {
		t.Fatalf("SetStructure failed: %v", err)
	}

	if analyzer.Structure != structure {
		t.Error("structure was not set correctly")
	}
}

func TestSetStructure_MissingModel(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	createDirs(t, tempDir, "controllers", "services", "repos", "mappers")

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	structure := Structure{
		Model:      "models",
		Controller: "controllers",
		Service:    "services",
		Repo:       "repos",
		Mapper:     "mappers",
	}

	err = analyzer.SetStructure(structure)
	if err == nil {
		t.Error("expected error when model path does not exist")
	}
	if err.Error() != "model path does not exist" {
		t.Errorf("expected 'model path does not exist', got %q", err.Error())
	}
}

func TestSetStructure_MissingController(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	createDirs(t, tempDir, "models", "services", "repos", "mappers")

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	structure := Structure{
		Model:      "models",
		Controller: "controllers",
		Service:    "services",
		Repo:       "repos",
		Mapper:     "mappers",
	}

	err = analyzer.SetStructure(structure)
	if err == nil {
		t.Error("expected error when controller path does not exist")
	}
	if err.Error() != "controller path does not exist" {
		t.Errorf("expected 'controller path does not exist', got %q", err.Error())
	}
}

func TestSetStructure_MissingService(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	createDirs(t, tempDir, "models", "controllers", "repos", "mappers")

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	structure := Structure{
		Model:      "models",
		Controller: "controllers",
		Service:    "services",
		Repo:       "repos",
		Mapper:     "mappers",
	}

	err = analyzer.SetStructure(structure)
	if err == nil {
		t.Error("expected error when service path does not exist")
	}
	if err.Error() != "service path does not exist" {
		t.Errorf("expected 'service path does not exist', got %q", err.Error())
	}
}

func TestSetStructure_MissingRepo(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	createDirs(t, tempDir, "models", "controllers", "services", "mappers")

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	structure := Structure{
		Model:      "models",
		Controller: "controllers",
		Service:    "services",
		Repo:       "repos",
		Mapper:     "mappers",
	}

	err = analyzer.SetStructure(structure)
	if err == nil {
		t.Error("expected error when repo path does not exist")
	}
	if err.Error() != "repo path does not exist" {
		t.Errorf("expected 'repo path does not exist', got %q", err.Error())
	}
}

func TestSetStructure_MissingMapper(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	createDirs(t, tempDir, "models", "controllers", "services", "repos")

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	structure := Structure{
		Model:      "models",
		Controller: "controllers",
		Service:    "services",
		Repo:       "repos",
		Mapper:     "mappers",
	}

	err = analyzer.SetStructure(structure)
	if err == nil {
		t.Error("expected error when mapper path does not exist")
	}
	if err.Error() != "mapper path does not exist" {
		t.Errorf("expected 'mapper path does not exist', got %q", err.Error())
	}
}

func TestPathExists_FileExists(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	createDirs(t, tempDir, "testdir")

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	exists, err := analyzer.pathExists(filepath.Join(tempDir, "testdir"))
	if err != nil {
		t.Fatalf("pathExists failed: %v", err)
	}

	if !exists {
		t.Error("pathExists should return true for existing path")
	}
}

func TestPathExists_FileNotExists(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	exists, err := analyzer.pathExists(filepath.Join(tempDir, "nonexistent"))
	if err != nil {
		t.Fatalf("pathExists failed: %v", err)
	}

	if exists {
		t.Error("pathExists should return false for non-existing path")
	}
}

func TestGetProjectName_WindowsLineEndings(t *testing.T) {
	tempDir := t.TempDir()

	goModPath := filepath.Join(tempDir, "go.mod")
	err := os.WriteFile(goModPath, []byte("module testproject\r\n"), 0644)
	if err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	if analyzer.ProjectName != "testproject" {
		t.Errorf("expected project name 'testproject', got %q", analyzer.ProjectName)
	}
}

func TestSetStructure_WithNestedPaths(t *testing.T) {
	tempDir, cleanup := createTempProject(t, true)
	defer cleanup()

	createDirs(t, tempDir, "internal/models", "internal/controllers", "pkg/services", "pkg/repos", "internal/mappers")

	analyzer, err := NewAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("NewAnalyzer failed: %v", err)
	}

	structure := Structure{
		Model:      "internal/models",
		Controller: "internal/controllers",
		Service:    "pkg/services",
		Repo:       "pkg/repos",
		Mapper:     "internal/mappers",
	}

	err = analyzer.SetStructure(structure)
	if err != nil {
		t.Fatalf("SetStructure failed: %v", err)
	}

	if analyzer.Structure != structure {
		t.Error("structure with nested paths was not set correctly")
	}
}
