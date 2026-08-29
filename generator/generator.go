package generator

import (
	"fmt"
	"os"
	"strings"
	"templegen/analyzer"
	"text/template"
	"unicode"
)

type structModel struct {
	ProjectName string
	Name        string
	NameSnake   string
	FieldsType  map[string]string
	Fields      []string
	FieldsSnake []string
}

type ParseStruct struct {
	Name      string   `json:"name"`
	FieldName []string `json:"fieldName"`
	Types     []string `json:"types"`
}

type Entity struct {
	Name   string
	Fields []Field
}

type Field struct {
	Name string
	Type string
}

type templateData struct {
	IsChecked bool
	Path string
}

func (s *structModel) validateFields() error {
	for key, value := range s.FieldsType {
		if len(key) == 0 {
			return fmt.Errorf("key is empty")
		}
		if len(value) == 0 {
			return fmt.Errorf("value is empty")
		}
		if strings.ContainsFunc(key, func(r rune) bool { return unicode.IsSymbol(r) }) {
			return fmt.Errorf("key %s isn't valid", key)
		}
		if unicode.IsDigit(rune(key[0])) {
			return fmt.Errorf("key %s can't start with a digit", key)
		}
		tempValue := value
		if tempValue[0] == '[' && len(tempValue) >= 2 {
			if tempValue[1] != ']' || len(tempValue) == 2 {
				return fmt.Errorf("wrong type: %s", tempValue)
			}
			tempValue = tempValue[2:]
		} else if tempValue[0] == '*' {
			if len(tempValue) == 1 {
				return fmt.Errorf("wrong type: %s", tempValue)
			}
			tempValue = tempValue[1:]
		}
		switch tempValue {
		case "int":
		case "int8":
		case "int16":
		case "int32":
		case "int64":
		case "uint":
		case "uint8":
		case "uint16":
		case "uint32":
		case "uint64":
		case "uintptr":
		case "byte":
		case "rune":
		case "float32":
		case "float64":
		case "complex64":
		case "complex128":
		case "string":
		case "bool":
		default:
			// TODO: Add struct type check
			return fmt.Errorf("unknown type: %s", value)
		}
	}

	return nil
}

type Generator struct {
	analyzer             *analyzer.Analyzer
	IsPathConfirmed      bool
	IsStructureConfirmed bool
	rawTemplates         []string
	templatesData        map[string]templateData
}

func NewGenerator() *Generator {
	return &Generator{}
}

func (g *Generator) GetProjectPath() string {
	if g.analyzer != nil {
		return g.analyzer.ProjectPath
	}

	return ""
}

func (g *Generator) AddTemplate(template string) {
	g.rawTemplates = append(g.rawTemplates, template)
}

func (g *Generator) SetTemplateData(key string, isChecked bool) error {
	if _, ok := g.templatesData[key]; ok {
		return fmt.Errorf("template with name %s already exists", key)
	}

	
}

func (g *Generator) SetStructure(structure analyzer.Structure) error {
	err := g.analyzer.SetStructure(structure)
	if err != nil {
		return err
	}

	g.IsStructureConfirmed = true

	return nil
}

func (g *Generator) SetAnalyzer(projectPath string) error {
	var err error
	g.analyzer, err = analyzer.NewAnalyzer(projectPath)
	if err != nil {
		return err
	}

	g.IsPathConfirmed = true

	return nil
}

func (g *Generator) Generate(parseModel ParseStruct) error {
	if !(g.IsPathConfirmed && g.IsStructureConfirmed) {
		return fmt.Errorf("path or structure not confirmed")
	}

	model, err := g.getStructModel(parseModel)
	if err != nil {
		return err
	}

	funcMap := template.FuncMap{
		"add": func(a int, b int) int {
			return a + b
		},
	}

	// structTemplateBytes, err := os.ReadFile("generator/templates/struct.tmpl") // TODO: Путь до шаблонов вынести с env
	// if err != nil {
	// 	return fmt.Errorf("failed to read template file: %w", err)
	// }
	// controllerTemplateBytes, err := os.ReadFile("generator/templates/controller.tmpl")
	// if err != nil {
	// 	return fmt.Errorf("failed to read template file: %w", err)
	// }
	// queryTemplateBytes, err := os.ReadFile("generator/templates/query.tmpl")
	// if err != nil {
	// 	return fmt.Errorf("failed to read template file: %w", err)
	// }
	// repoTemplateBytes, err := os.ReadFile("generator/templates/repo.tmpl")
	// if err != nil {
	// 	return fmt.Errorf("failed to read template file: %w", err)
	// }
	// serviceTemplateBytes, err := os.ReadFile("generator/templates/service.tmpl")
	// if err != nil {
	// 	return fmt.Errorf("failed to read template file: %w", err)
	// }
	// mapperTemplateBytes, err := os.ReadFile("generator/templates/mapper.tmpl")
	// if err != nil {
	// 	return fmt.Errorf("failed to read template file: %w", err)
	// }

	// structTemplate := string(structTemplateBytes)
	// controllerTemplate := string(controllerTemplateBytes)
	// queryTemplate := string(queryTemplateBytes)
	// repoTemplate := string(repoTemplateBytes)
	// serviceTemplate := string(serviceTemplateBytes)
	// mapperTemplate := string(mapperTemplateBytes)

	// Paste templates in loop
	structMust := template.Must(template.New("struct").Funcs(funcMap).Parse(structTemplate))
	controllerMust := template.Must(template.New("controller").Funcs(funcMap).Parse(controllerTemplate))
	queryMust := template.Must(template.New("query").Funcs(funcMap).Parse(queryTemplate))
	repoMust := template.Must(template.New("repo").Funcs(funcMap).Parse(repoTemplate))
	serviceMust := template.Must(template.New("service").Funcs(funcMap).Parse(serviceTemplate))
	mapperMust := template.Must(template.New("mapper").Funcs(funcMap).Parse(mapperTemplate))

	structPath := g.analyzer.ProjectPath + fmt.Sprintf("%s/%s.go", g.analyzer.Structure.Model, model.NameSnake)
	file, err := os.Create(structPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	err = structMust.ExecuteTemplate(file, "struct", model)
	if err != nil {
		file.Close()
		os.Remove(structPath)
		return fmt.Errorf("failed to execute template: %w", err)
	}

	controllerPath := g.analyzer.ProjectPath + fmt.Sprintf("%s/%s.go", g.analyzer.Structure.Controller, model.NameSnake)
	controllerFile, err := os.Create(controllerPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer controllerFile.Close()

	err = controllerMust.ExecuteTemplate(controllerFile, "controller", model)
	if err != nil {
		controllerFile.Close()
		os.Remove(controllerPath)
		return fmt.Errorf("failed to execute template: %w", err)
	}

	queryPath := g.analyzer.ProjectPath + fmt.Sprintf("%s/%s_queries.go", g.analyzer.Structure.Repo, model.NameSnake)
	queryFile, err := os.Create(queryPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer queryFile.Close()

	err = queryMust.ExecuteTemplate(queryFile, "query", model)
	if err != nil {
		queryFile.Close()
		os.Remove(queryPath)
		return fmt.Errorf("failed to execute template: %w", err)
	}

	repoPath := g.analyzer.ProjectPath + fmt.Sprintf("%s/%s.go", g.analyzer.Structure.Repo, model.NameSnake)
	repoFile, err := os.Create(repoPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer repoFile.Close()

	err = repoMust.ExecuteTemplate(repoFile, "repo", model)
	if err != nil {
		repoFile.Close()
		os.Remove(repoPath)
		return fmt.Errorf("failed to execute template: %w", err)
	}

	servicePath := g.analyzer.ProjectPath + fmt.Sprintf("%s/%s.go", g.analyzer.Structure.Service, model.NameSnake)
	serviceFile, err := os.Create(servicePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer serviceFile.Close()

	err = serviceMust.ExecuteTemplate(serviceFile, "service", model)
	if err != nil {
		serviceFile.Close()
		os.Remove(servicePath)
		return fmt.Errorf("failed to execute template: %w", err)
	}

	mapperPath := g.analyzer.ProjectPath + fmt.Sprintf("%s/%s.go", g.analyzer.Structure.Mapper, model.NameSnake)
	mapperFile, err := os.Create(mapperPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer mapperFile.Close()

	err = mapperMust.ExecuteTemplate(mapperFile, "mapper", model)
	if err != nil {
		mapperFile.Close()
		os.Remove(mapperPath)
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

func (g *Generator) getStructModel(parseModel ParseStruct) (*structModel, error) {
	fieldsType := map[string]string{}
	for idx := range parseModel.FieldName {
		fieldsType[parseModel.FieldName[idx]] = parseModel.Types[idx]
	}
	model := structModel{
		Name:       parseModel.Name,
		Fields:     parseModel.FieldName,
		FieldsType: fieldsType,
	}

	err := model.validateFields()
	if err != nil {
		return nil, err
	}

	model.NameSnake = g.toSnakeCase(model.Name)
	model.FieldsSnake = make([]string, len(model.Fields))
	for i, field := range model.Fields {
		model.FieldsSnake[i] = g.toSnakeCase(field)
	}
	model.ProjectName = g.analyzer.ProjectName

	return &model, nil
}

func (g *Generator) toSnakeCase(name string) string {
	var result []rune
	for i, r := range name {
		if unicode.IsUpper(r) && i > 0 && !unicode.IsUpper(rune(name[i-1])) {
			result = append(result, '_')
		}
		result = append(result, unicode.ToLower(r))
	}
	return string(result)
}
