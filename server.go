package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"templegen/analyzer"
	"templegen/generator"
)

// Перенести в отдельный файл или еще куда
type Entity struct {
	Name   string
	Fields []Field
}

type Field struct {
	Name string
	Type string
}

type Server struct {
	Generator *generator.Generator
	tmpl      *template.Template
	Entity    Entity
}

func NewServer() (*Server, error) {
	tmpl, err := template.ParseGlob("front/*.html")
	if err != nil {
		return nil, err
	}

	return &Server{
		Generator: generator.NewGenerator(),
		tmpl:      tmpl,
	}, nil
}

func (s *Server) Serve() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/", s.GetPage)
	mux.HandleFunc("/set-project", s.SetProjectPath)
	mux.HandleFunc("/set-struct", s.SetProjectStructure)
	mux.HandleFunc("/add-field", s.AddField)
	mux.HandleFunc("/generate", s.GenerateTemplate)
	log.Println("start listening on 8080")
	return http.ListenAndServe(":8080", mux)
}

func (s *Server) GenerateTemplate(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	model := generator.ParseStruct{}
	dataBytes, err := io.ReadAll(r.Body)
	if err != nil {
		s.setError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = json.Unmarshal(dataBytes, &model)
	if err != nil {
		s.setError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.Entity.Name = model.Name

	for i := 0; i < len(model.FieldName); i++ {
		s.Entity.Fields = append(s.Entity.Fields, Field{
			Name: model.FieldName[i],
			Type: model.Types[i],
		})
	}

	err = s.Generator.Generate(model)
	if err != nil {
		s.setError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Write([]byte("Succesfully generated!"))
}

func (s *Server) SetProjectPath(w http.ResponseWriter, r *http.Request) {
	path := r.FormValue("path")
	if path == "" {
		s.setError(w, http.StatusBadRequest, "wrong path to project")
		return
	}

	err := s.Generator.SetAnalyzer(path)
	if err != nil {
		s.setError(w, http.StatusBadRequest, err.Error())
		return
	}

	tmpl := template.Must(template.ParseFiles("front/project_page.html"))
	tmpl.Execute(w, nil)
}

func (s *Server) setError(w http.ResponseWriter, code int, errDescription string) {
	fmt.Println(errDescription)
	w.WriteHeader(code)
	if errDescription == "" {
		w.Write([]byte("internal error"))
		return
	}
	w.Write([]byte(errDescription))
}

func (s *Server) AddField(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("front/entity_row.html"))
	tmpl.Execute(w, nil)
}

func (s *Server) SetProjectStructure(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	structure := analyzer.Structure{}
	dataBytes, err := io.ReadAll(r.Body)
	if err != nil {
		s.setError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = json.Unmarshal(dataBytes, &structure)
	if err != nil {
		s.setError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = s.Generator.SetStructure(structure)
	if err != nil {
		s.setError(w, http.StatusBadRequest, err.Error())
		return
	}

	tmpl := template.Must(template.ParseFiles("front/entity_page.html"))
	tmpl.Execute(w, map[string]Entity{
		"entity": s.Entity,
	})
}

func (s *Server) GetPage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("front/main.html"))
	switch {
	case s.Generator.IsStructureConfirmed && s.Generator.IsPathConfirmed:
		// return generate page

	case s.Generator.IsPathConfirmed:
		// return project page
		s.tmpl.ExecuteTemplate(w, "project_page.html", nil)
	default:
		// return main page
		fileByte, err := os.ReadFile("front/path_page.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		tmpl.Execute(w, template.HTML(fileByte))
	}
}
