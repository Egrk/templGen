package templator

import (
	"errors"
	"io/fs"
	"os"

	"gopkg.in/yaml.v3"
)

const templatePath = "../projectTemplate.yaml"

type template struct {
	models      []string
	controllers []string
	services    []string
	repo        []string
}

type Templator struct {
	ProjectPath string
	Template    template
}

func NewTemplator(projectPath string) (*Templator, error) {
	templator := &Templator{
		ProjectPath: projectPath,
	}
	if templator.ProjectPath[len(templator.ProjectPath)-1] != '/' {
		templator.ProjectPath += "/"
	}
	err := templator.getTemplate()
	if err != nil {
		return nil, err
	}

	return templator, nil
}

func (t *Templator) getTemplate() error {
	file, err := os.ReadFile(templatePath)
	if err != nil {
		return err
	}

	template := template{}
	err = yaml.Unmarshal(file, &template)
	if err != nil {
		return err
	}

	t.Template = template
	err = t.validateTemplate()
	if err != nil {
		return err
	}

	return nil
}

func (t *Templator) validateTemplate() error {
	for _, model := range t.Template.models {
		exists, err := t.pathExists(t.ProjectPath + model)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("model path does not exist")
		}
	}
	for _, controller := range t.Template.controllers {
		exists, err := t.pathExists(t.ProjectPath + controller)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("controller path does not exist")
		}
	}
	for _, service := range t.Template.services {
		exists, err := t.pathExists(t.ProjectPath + service)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("service path does not exist")
		}
	}
	for _, repo := range t.Template.repo {
		exists, err := t.pathExists(t.ProjectPath + repo)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("repo path does not exist")
		}
	}

	return nil
}

func (t *Templator) pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}
