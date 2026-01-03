package analyzer

import (
	"bufio"
	"errors"
	"io"
	"io/fs"
	"os"
)

type Structure struct {
	Model      string `json:"model"`
	Controller string `json:"controller"`
	Service    string `json:"service"`
	Repo       string `json:"repo"`
	Mapper     string `json:"mapper"`
}

type Analyzer struct {
	ProjectPath string
	ProjectName string
	Structure   Structure
}

func NewAnalyzer(projectPath string) (*Analyzer, error) {
	analyzer := &Analyzer{
		ProjectPath: projectPath,
	}
	if analyzer.ProjectPath[len(analyzer.ProjectPath)-1] != '/' {
		analyzer.ProjectPath += "/"
	}
	err := analyzer.getProjectName()
	if err != nil {
		return nil, err
	}

	return analyzer, nil
}

func (t *Analyzer) SetStructure(structure Structure) error {
	t.Structure = structure
	err := t.validateStructure()
	if err != nil {
		return err
	}

	return nil
}

func (t *Analyzer) getProjectName() error {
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
	if err != nil {
		return err
	}

	if t.ProjectName[len(t.ProjectName)-2:] == "\r\n" {
		t.ProjectName = t.ProjectName[:len(t.ProjectName)-2]
	} else {
		t.ProjectName = t.ProjectName[:len(t.ProjectName)-1]
	}

	return nil
}

func (t *Analyzer) validateStructure() error {
	exists, err := t.pathExists(t.ProjectPath + t.Structure.Model)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("model path does not exist")
	}

	exists, err = t.pathExists(t.ProjectPath + t.Structure.Controller)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("controller path does not exist")
	}

	exists, err = t.pathExists(t.ProjectPath + t.Structure.Service)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("service path does not exist")
	}

	exists, err = t.pathExists(t.ProjectPath + t.Structure.Repo)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("repo path does not exist")
	}

	exists, err = t.pathExists(t.ProjectPath + t.Structure.Mapper)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("mapper path does not exist")
	}

	return nil
}

func (t *Analyzer) pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}
