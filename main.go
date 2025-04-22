package main

import (
	"fmt"
	"templegen/generator"
	"templegen/templator"
)

var modelSample = []byte(`
{
	"name": "Sample",
	"fields": {
		"Field1": "int64",
		"Field2": "[]string",
		"Field3": "bool",
		"Field4": "*int"
	}
}`)

func main() {
	templator.NewTemplator("testProject")
	fmt.Println("all good!")
	gen, err := generator.NewGeneretor()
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