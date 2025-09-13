package main

import (
	"html/template"
	"log"
	"net/http"
	"path"
	"templegen/generator"
)

type Server struct {
	Generator *generator.Generator
	tmpl      *template.Template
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
	return http.ListenAndServe(":8080", mux)
}

func (s *Server) SetProjectStructure(w http.ResponseWriter, r *http.Request) {
	
}

func (s *Server) SetProjectPath(w http.ResponseWriter, r *http.Request) {
	var path string
	path = r.FormValue("path")

	log.Println(path)
	err := s.Generator.SetAnalyzer(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.GetPage(w, r)
}

func (s *Server) GetPage(w http.ResponseWriter, r *http.Request) {
	switch {
	case s.Generator.IsStructureConfirmed && s.Generator.IsPathConfirmed:
		// return generate page

	case s.Generator.IsPathConfirmed:
		// return project page

	default:
		// return main page
		s.tmpl.ExecuteTemplate(w, "main.html", nil)
	}
}
