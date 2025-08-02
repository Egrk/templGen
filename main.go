package main

import (
	"fmt"
	"templegen/generator"
	"templegen/templator"
)

var modelSample = []byte(`
{
	"name": "User",
	"fields": ["Names", "IsActive", "Count"],
	"fields_type": {
		"Names": "string",
		"IsActive": "bool",
		"Count": "*int"
	}
}`)

func main() {
	templ, err := templator.NewTemplator("/home/egrk/projects/testproject") // TODO: Путь до проекта вынести в конфиг
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("all good!")
	gen, err := generator.NewGeneretor(*templ)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = gen.Generate(modelSample)
	if err != nil {
		fmt.Println(err)
		return
	}
}