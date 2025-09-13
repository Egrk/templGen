package main

import (
	"log"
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
	server, err := NewServer()
	if err != nil {
		log.Fatal(err)
	}

	err = server.Serve()
	if err != nil {
		log.Fatal(err)
	}

	// templ, err := templator.NewAnalyzer("/home/egrk/projects/testproject") // TODO: Путь до проекта вынести в конфиг
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// fmt.Println("all good!")
	// gen, err := generator.NewGenerator(*templ)
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }

	// err = gen.Generate(modelSample)
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
}
