package main

import (
	"fmt"
	"templegen/generator"
	"templegen/templator"
)

var modelSample = []byte(`
{
	"name": "User",
	"fields": ["ID", "Names", "IsActive", "Count"],
	"fields_type": {
		"ID": "int64",
		"Names": "string",
		"IsActive": "bool",
		"Count": "*int"
	}
}`)

func main() {
	templ, err := templator.NewTemplator("D:\\Projects\\Go\\testproject")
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