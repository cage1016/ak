package generator

import (
	"regexp"

	"github.com/cage1016/ak/fs"
	"github.com/cage1016/ak/template"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

var artifactPrefixRe = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

type MakefileGenerator struct{}

func (mf *MakefileGenerator) Generate() error {
	te := template.NewEngine()
	defaultFs := fs.Get()

	workflowFolder := viper.GetString("workflow.folder")
	if workflowFolder == "" {
		workflowFolder = ".workflow"
	}

	workflowName := artifactPrefixRe.ReplaceAllString(viper.GetString("workflow.name"), "")
	if workflowName == "" {
		workflowName = "AlfredWorkflow"
	}

	data, err := te.Execute("makefile", map[string]interface{}{
		"GoModPackage":   viper.GetString("go_mod_package"),
		"WorkflowFolder": workflowFolder,
		"WorkflowName":   workflowName,
	})
	if err != nil {
		return err
	}

	err = defaultFs.WriteFile("Makefile", data, viper.GetBool("ak_force"))
	if err != nil {
		return err
	}
	logrus.Debugf("wrote Makefile")

	return nil
}

func NewMakefileGenerator() *MakefileGenerator {
	return &MakefileGenerator{}
}
