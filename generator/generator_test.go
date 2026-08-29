package generator

import (
	"os"
	"path/filepath"
	"strings"
	"templegen/analyzer"
	"testing"
)

func createTempGenerator(t *testing.T) (string, *Generator, func()) {
	tempDir := t.TempDir()

	goModPath := filepath.Join(tempDir, "go.mod")
	err := os.WriteFile(goModPath, []byte("module testproject\n"), 0644)
	if err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	dirs := []string{"models", "controllers", "services", "repos", "mappers"}
	for _, dir := range dirs {
		err := os.MkdirAll(filepath.Join(tempDir, dir), 0755)
		if err != nil {
			t.Fatalf("failed to create directory: %v", err)
		}
	}

	gen := NewGenerator()

	cleanup := func() {
		os.RemoveAll(tempDir)
	}

	return tempDir, gen, cleanup
}

func TestNewGenerator(t *testing.T) {
	gen := NewGenerator()

	if gen == nil {
		t.Error("NewGenerator should not be nil")
	}

	if gen.IsPathConfirmed {
		t.Error("IsPathConfirmed should be false initially")
	}

	if gen.IsStructureConfirmed {
		t.Error("IsStructureConfirmed should be false initially")
	}
}

func TestSetAnalyzer_Success(t *testing.T) {
	tempDir, gen, cleanup := createTempGenerator(t)
	defer cleanup()

	err := gen.SetAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("SetAnalyzer failed: %v", err)
	}

	if !gen.IsPathConfirmed {
		t.Error("IsPathConfirmed should be true after SetAnalyzer")
	}

	if gen.analyzer == nil {
		t.Error("analyzer should not be nil")
	}
}

func TestSetAnalyzer_InvalidPath(t *testing.T) {
	gen := NewGenerator()

	err := gen.SetAnalyzer("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Error("expected error for invalid path")
	}

	if gen.IsPathConfirmed {
		t.Error("IsPathConfirmed should be false on error")
	}
}

func TestGetProjectPath_NoAnalyzer(t *testing.T) {
	gen := NewGenerator()

	projectPath := gen.GetProjectPath()
	if projectPath != "" {
		t.Errorf("expected empty string, got %q", projectPath)
	}
}

func TestGetProjectPath_WithAnalyzer(t *testing.T) {
	tempDir, gen, cleanup := createTempGenerator(t)
	defer cleanup()

	err := gen.SetAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("SetAnalyzer failed: %v", err)
	}

	projectPath := gen.GetProjectPath()
	if !strings.Contains(projectPath, tempDir) {
		t.Errorf("expected path to contain %q, got %q", tempDir, projectPath)
	}

	if projectPath[len(projectPath)-1] != '/' {
		t.Error("project path should end with /")
	}
}

func TestSetStructure_Success(t *testing.T) {
	tempDir, gen, cleanup := createTempGenerator(t)
	defer cleanup()

	err := gen.SetAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("SetAnalyzer failed: %v", err)
	}

	structure := analyzer.Structure{
		Model:      "models",
		Controller: "controllers",
		Service:    "services",
		Repo:       "repos",
		Mapper:     "mappers",
	}

	err = gen.SetStructure(structure)
	if err != nil {
		t.Fatalf("SetStructure failed: %v", err)
	}

	if !gen.IsStructureConfirmed {
		t.Error("IsStructureConfirmed should be true after SetStructure")
	}
}

func TestSetStructure_MissingAnalyzer(t *testing.T) {
	gen := NewGenerator()

	structure := analyzer.Structure{
		Model:      "models",
		Controller: "controllers",
		Service:    "services",
		Repo:       "repos",
		Mapper:     "mappers",
	}

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic when analyzer is not set")
		}
	}()

	gen.SetStructure(structure)
}

func TestSetStructure_InvalidPaths(t *testing.T) {
	tempDir, gen, cleanup := createTempGenerator(t)
	defer cleanup()

	err := gen.SetAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("SetAnalyzer failed: %v", err)
	}

	structure := analyzer.Structure{
		Model:      "nonexistent",
		Controller: "controllers",
		Service:    "services",
		Repo:       "repos",
		Mapper:     "mappers",
	}

	err = gen.SetStructure(structure)
	if err == nil {
		t.Error("expected error for invalid structure paths")
	}

	if gen.IsStructureConfirmed {
		t.Error("IsStructureConfirmed should be false on error")
	}
}

func TestToSnakeCase(t *testing.T) {
	gen := NewGenerator()

	tests := []struct {
		input    string
		expected string
	}{
		{"UserProfile", "user_profile"},
		{"User", "user"},
		{"UserId", "user_id"},
		{"HTTPServer", "httpserver"},
		{"user", "user"},
		{"userProfile", "user_profile"},
		{"UserProfileData", "user_profile_data"},
		{"ID", "id"},
		{"TestABCDef", "test_abcdef"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := gen.toSnakeCase(tt.input)
			if result != tt.expected {
				t.Errorf("toSnakeCase(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestStructModel_ValidateFields_Success(t *testing.T) {
	tests := []struct {
		name   string
		fields map[string]string
	}{
		{
			name: "single field",
			fields: map[string]string{
				"id": "int",
			},
		},
		{
			name: "multiple fields",
			fields: map[string]string{
				"id":    "int",
				"name":  "string",
				"email": "string",
				"age":   "int32",
			},
		},
		{
			name: "pointer types",
			fields: map[string]string{
				"id":   "int",
				"data": "*string",
			},
		},
		{
			name: "slice types",
			fields: map[string]string{
				"id":   "int",
				"tags": "[]string",
			},
		},
		{
			name: "all numeric types",
			fields: map[string]string{
				"a": "int",
				"b": "int8",
				"c": "int16",
				"d": "int32",
				"e": "int64",
				"f": "uint",
				"g": "uint8",
				"h": "uint16",
				"i": "uint32",
				"j": "uint64",
				"k": "uintptr",
				"l": "byte",
				"m": "rune",
				"n": "float32",
				"o": "float64",
				"p": "complex64",
				"q": "complex128",
			},
		},
		{
			name: "bool and string",
			fields: map[string]string{
				"active": "bool",
				"name":   "string",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := &structModel{
				FieldsType: tt.fields,
			}

			err := model.validateFields()
			if err != nil {
				t.Errorf("validateFields failed: %v", err)
			}
		})
	}
}

func TestStructModel_ValidateFields_EmptyKey(t *testing.T) {
	model := &structModel{
		FieldsType: map[string]string{
			"": "int",
		},
	}

	err := model.validateFields()
	if err == nil {
		t.Error("expected error for empty key")
	}
	if !strings.Contains(err.Error(), "key is empty") {
		t.Errorf("expected 'key is empty' error, got: %v", err)
	}
}

func TestStructModel_ValidateFields_EmptyValue(t *testing.T) {
	model := &structModel{
		FieldsType: map[string]string{
			"id": "",
		},
	}

	err := model.validateFields()
	if err == nil {
		t.Error("expected error for empty value")
	}
	if !strings.Contains(err.Error(), "value is empty") {
		t.Errorf("expected 'value is empty' error, got: %v", err)
	}
}

func TestStructModel_ValidateFields_SymbolInKey(t *testing.T) {
	model := &structModel{
		FieldsType: map[string]string{
			"user©id": "int",
		},
	}

	err := model.validateFields()
	if err == nil {
		t.Error("expected error for symbol in key")
	}
	if !strings.Contains(err.Error(), "isn't valid") {
		t.Errorf("expected validation error for symbol, got: %v", err)
	}
}

func TestStructModel_ValidateFields_StartsWithDigit(t *testing.T) {
	model := &structModel{
		FieldsType: map[string]string{
			"1id": "int",
		},
	}

	err := model.validateFields()
	if err == nil {
		t.Error("expected error for key starting with digit")
	}
	if !strings.Contains(err.Error(), "can't start with a digit") {
		t.Errorf("expected digit error, got: %v", err)
	}
}

func TestStructModel_ValidateFields_UnknownType(t *testing.T) {
	model := &structModel{
		FieldsType: map[string]string{
			"id": "unknowntype",
		},
	}

	err := model.validateFields()
	if err == nil {
		t.Error("expected error for unknown type")
	}
	if !strings.Contains(err.Error(), "unknown type") {
		t.Errorf("expected unknown type error, got: %v", err)
	}
}

func TestStructModel_ValidateFields_WrongSliceType(t *testing.T) {
	model := &structModel{
		FieldsType: map[string]string{
			"tags": "[]",
		},
	}

	err := model.validateFields()
	if err == nil {
		t.Error("expected error for wrong slice type")
	}
	if !strings.Contains(err.Error(), "wrong type") {
		t.Errorf("expected wrong type error, got: %v", err)
	}
}

func TestStructModel_ValidateFields_WrongPointerType(t *testing.T) {
	model := &structModel{
		FieldsType: map[string]string{
			"data": "*",
		},
	}

	err := model.validateFields()
	if err == nil {
		t.Error("expected error for wrong pointer type")
	}
	if !strings.Contains(err.Error(), "wrong type") {
		t.Errorf("expected wrong type error, got: %v", err)
	}
}

func TestStructModel_ValidateFields_SliceOfPointers(t *testing.T) {
	model := &structModel{
		FieldsType: map[string]string{
			"data": "[]*int",
		},
	}

	err := model.validateFields()
	if err == nil {
		t.Errorf("validateFields should fail for []*int (pointer inside slice)")
	}
}

func TestGetStructModel_Success(t *testing.T) {
	tempDir, gen, cleanup := createTempGenerator(t)
	defer cleanup()

	err := gen.SetAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("SetAnalyzer failed: %v", err)
	}

	parseModel := ParseStruct{
		Name:      "UserProfile",
		FieldName: []string{"id", "name", "email"},
		Types:     []string{"int", "string", "string"},
	}

	model, err := gen.getStructModel(parseModel)
	if err != nil {
		t.Fatalf("getStructModel failed: %v", err)
	}

	if model.Name != "UserProfile" {
		t.Errorf("expected name 'UserProfile', got %q", model.Name)
	}

	if model.NameSnake != "user_profile" {
		t.Errorf("expected snake case 'user_profile', got %q", model.NameSnake)
	}

	if len(model.Fields) != 3 {
		t.Errorf("expected 3 fields, got %d", len(model.Fields))
	}

	if len(model.FieldsSnake) != 3 {
		t.Errorf("expected 3 snake case fields, got %d", len(model.FieldsSnake))
	}

	if model.ProjectName != "testproject" {
		t.Errorf("expected project name 'testproject', got %q", model.ProjectName)
	}
}

func TestGetStructModel_InvalidFields(t *testing.T) {
	tempDir, gen, cleanup := createTempGenerator(t)
	defer cleanup()

	err := gen.SetAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("SetAnalyzer failed: %v", err)
	}

	parseModel := ParseStruct{
		Name:      "UserProfile",
		FieldName: []string{"id", "1invalid"},
		Types:     []string{"int", "string"},
	}

	_, err = gen.getStructModel(parseModel)
	if err == nil {
		t.Error("expected error for invalid field name")
	}
}

func TestGetStructModel_MismatchedFieldsAndTypes(t *testing.T) {
	tempDir, gen, cleanup := createTempGenerator(t)
	defer cleanup()

	err := gen.SetAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("SetAnalyzer failed: %v", err)
	}

	parseModel := ParseStruct{
		Name:      "UserProfile",
		FieldName: []string{"id", "name"},
		Types:     []string{"int"}, // Missing type
	}

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for mismatched field and type counts")
		}
	}()

	gen.getStructModel(parseModel)
}

func TestGenerate_PathNotConfirmed(t *testing.T) {
	gen := NewGenerator()

	parseModel := ParseStruct{
		Name:      "User",
		FieldName: []string{"id"},
		Types:     []string{"int"},
	}

	err := gen.Generate(parseModel)
	if err == nil {
		t.Error("expected error when path not confirmed")
	}
	if !strings.Contains(err.Error(), "path or structure not confirmed") {
		t.Errorf("expected confirmation error, got: %v", err)
	}
}

func TestGenerate_StructureNotConfirmed(t *testing.T) {
	tempDir, gen, cleanup := createTempGenerator(t)
	defer cleanup()

	err := gen.SetAnalyzer(tempDir)
	if err != nil {
		t.Fatalf("SetAnalyzer failed: %v", err)
	}

	parseModel := ParseStruct{
		Name:      "User",
		FieldName: []string{"id"},
		Types:     []string{"int"},
	}

	err = gen.Generate(parseModel)
	if err == nil {
		t.Error("expected error when structure not confirmed")
	}
}

func TestFieldStruct(t *testing.T) {
	field := Field{
		Name: "UserID",
		Type: "int",
	}

	if field.Name != "UserID" {
		t.Errorf("expected name 'UserID', got %q", field.Name)
	}

	if field.Type != "int" {
		t.Errorf("expected type 'int', got %q", field.Type)
	}
}

func TestEntityStruct(t *testing.T) {
	fields := []Field{
		{Name: "ID", Type: "int"},
		{Name: "Name", Type: "string"},
	}

	entity := Entity{
		Name:   "User",
		Fields: fields,
	}

	if entity.Name != "User" {
		t.Errorf("expected name 'User', got %q", entity.Name)
	}

	if len(entity.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(entity.Fields))
	}
}

func TestParseStruct(t *testing.T) {
	parseStruct := ParseStruct{
		Name:      "UserProfile",
		FieldName: []string{"id", "name"},
		Types:     []string{"int", "string"},
	}

	if parseStruct.Name != "UserProfile" {
		t.Errorf("expected name 'UserProfile', got %q", parseStruct.Name)
	}

	if len(parseStruct.FieldName) != 2 {
		t.Errorf("expected 2 field names, got %d", len(parseStruct.FieldName))
	}

	if len(parseStruct.Types) != 2 {
		t.Errorf("expected 2 types, got %d", len(parseStruct.Types))
	}
}
