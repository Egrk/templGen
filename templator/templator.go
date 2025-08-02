package templator

import (
	"bufio"
	"errors"
	"io"
	"io/fs"
	"os"

	"gopkg.in/yaml.v3"
)

const templatePath = "./projectTemplate.yaml"

type Template struct {
	Model      string
	Controller string
	Service    string
	Repo       string
	Mapper     string
}

type Templator struct {
	ProjectPath string
	ProjectName string
	Template    Template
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

	template := Template{}
	err = yaml.Unmarshal(file, &template)
	if err != nil {
		return err
	}

	t.Template = template
	err = t.validateTemplate()
	if err != nil {
		return err
	}
	
	err = t.getProjectName()
	if err != nil {
		return err
	}

	return nil
}

func (t *Templator) getProjectName() error {
	file, err := os.Open(t.ProjectPath + "/go.mod")
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Seek(7, io.SeekStart)
	if err != nil {
		return err
	}

	fReader := bufio.NewReader(file)
	t.ProjectName, err = fReader.ReadString('\n')
	t.ProjectName = t.ProjectName[:len(t.ProjectName)-1]

	return nil
}

func (t *Templator) validateTemplate() error {
	exists, err := t.pathExists(t.ProjectPath + t.Template.Model)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("model path does not exist")
	}

	exists, err = t.pathExists(t.ProjectPath + t.Template.Controller)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("controller path does not exist")
	}

	exists, err = t.pathExists(t.ProjectPath + t.Template.Service)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("service path does not exist")
	}

	exists, err = t.pathExists(t.ProjectPath + t.Template.Repo)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("repo path does not exist")
	}

	exists, err = t.pathExists(t.ProjectPath + t.Template.Mapper)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("mapper path does not exist")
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
