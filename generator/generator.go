package generator

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

type structModel struct {
	Name   string            `json:"name"`
	Fields map[string]string `json:"fields"`
}

func (s *structModel) validateFields() error {
	for key, value := range s.Fields {
		if len(key) == 0 {
			return fmt.Errorf("key is empty")
		}
		if len(value) == 0 {
			return fmt.Errorf("value is empty")
		}
		if !strings.ContainsFunc(key, func(r rune) bool { return unicode.IsDigit(r) || unicode.IsSymbol(r) }) {
			return fmt.Errorf("key %s isn't valid", key)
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
}

func NewGeneretor() (*Generator, error) {
	return &Generator{}, nil
}

func (g *Generator) Generate(jsonModel []byte) error {
	model, err := g.getStructModel(jsonModel)
	if err != nil {
		return err
	}

	

	return nil
}

func (g *Generator) getStructModel(jsonModel []byte) (*structModel, error) {
	model := structModel{}
	err := json.Unmarshal(jsonModel, &model)
	if err != nil {
		return nil, err
	}

	err = model.validateFields()
	if err != nil {
		return nil, err
	}

	return &model, nil
}
