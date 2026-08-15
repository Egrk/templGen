package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"strings"
	"templegen/analyzer"
	"templegen/generator"
)

type Server struct {
	Generator *generator.Generator
	tmpl      *template.Template
	Entity    generator.Entity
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

	mux.HandleFunc("/page/path", func(w http.ResponseWriter, r *http.Request) {
		if err := s.tmpl.ExecuteTemplate(w, "path_page.html", s.Generator.GetProjectPath()); err != nil {
			s.setError(w, http.StatusInternalServerError, err.Error())
			return
		}
	})
	mux.HandleFunc("/page/project", func(w http.ResponseWriter, r *http.Request) {
		if !s.Generator.IsPathConfirmed {
			s.setError(w, http.StatusBadRequest, "path isn't confirmed")
			return
		}
		if err := s.tmpl.ExecuteTemplate(w, "project_page.html", nil); err != nil {
			s.setError(w, http.StatusInternalServerError, err.Error())
			return
		}
	})
	mux.HandleFunc("/page/entity", func(w http.ResponseWriter, r *http.Request) {
		if !(s.Generator.IsStructureConfirmed && s.Generator.IsPathConfirmed) {
			s.setError(w, http.StatusBadRequest, "path or structure isn't confirmed")
			return
		}
		if err := s.tmpl.ExecuteTemplate(w, "entity_page.html", map[string]generator.Entity{"entity": s.Entity}); err != nil {
			s.setError(w, http.StatusInternalServerError, err.Error())
			return
		}
	})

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
		s.Entity.Fields = append(s.Entity.Fields, generator.Field{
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

func (s *Server) AddTemplate(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("file")
	if err != nil {
		s.setError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer file.Close()

	buf := &strings.Builder{}
	_, err = io.Copy(buf, file)
	if err != nil {
		s.setError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.Generator.AddTemplate(buf.String())

	tmpl := template.Must(template.ParseFiles("front/project_row.html"))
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
	tmpl.Execute(w, map[string]generator.Entity{
		"entity": s.Entity,
	})
}

func (s *Server) GetPage(w http.ResponseWriter, r *http.Request) {
	buf := bytes.NewBuffer([]byte{})
	switch {
	case s.Generator.IsStructureConfirmed && s.Generator.IsPathConfirmed:
		// return generate page
		err := s.tmpl.ExecuteTemplate(buf, "entity_page.html", map[string]generator.Entity{
			"entity": s.Entity,
		})
		if err != nil {
			s.setError(w, http.StatusInternalServerError, err.Error())
			return
		}
	case s.Generator.IsPathConfirmed:
		// return project page
		err := s.tmpl.ExecuteTemplate(buf, "project_page.html", nil) // TODO: set data
		if err != nil {
			s.setError(w, http.StatusInternalServerError, err.Error())
			return
		}
	default:
		// return main page
		err := s.tmpl.ExecuteTemplate(buf, "path_page.html", s.Generator.GetProjectPath())
		if err != nil {
			s.setError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	err := s.tmpl.ExecuteTemplate(w, "main.html", template.HTML(buf.Bytes()))
	if err != nil {
		s.setError(w, http.StatusInternalServerError, err.Error())
		return
	}
}
