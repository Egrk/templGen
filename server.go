package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"templegen/generator"
)

type Server struct {
	Generator *generator.Generator
	tmpl      *template.Template
	Fields    []Entity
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
	
}

func (s *Server) SetProjectStructure(w http.ResponseWriter, r *http.Request) {
	var entities, service, mapper, controller, repo string
	entities = r.FormValue("model")
	service = r.FormValue("service")
	mapper = r.FormValue("mapper")
	controller = r.FormValue("controller")
	repo = r.FormValue("repo")
	
	projectStructure := analyzer.Structure{
		Model: entities,
		Service: service,
		Mapper: mapper,
		Controller: controller,
		Repo: repo,
	}

	err := s.Generator.SetStructure(projectStructure)
	if err != nil {
		log.Println(err)
	}
	log.Println("structure successfully setted")

	for i := 0; i < len(esd.FieldName); i++ {
		s.Fields = append(s.Fields, Entity{
			Name: esd.FieldName[i],
			Type: esd.Types[i],
		})
	}
}

func (s *Server) SetProjectPath(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("front/project_page.html"))
	tmpl.Execute(w, nil)
}

	log.Println(path)
	err := s.Generator.SetAnalyzer(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("path %s setted", path)

func (s *Server) SetProjectStructure(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("front/entity_page.html"))
	tmpl.Execute(w, map[string][]Entity{
		"fields": s.Fields,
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
