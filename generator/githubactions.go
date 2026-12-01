package generator

import (
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"

	"github.com/cage1016/ak/fs"
	"github.com/cage1016/ak/template"
)

type GithubActionGenerator struct {
	Enabled_Code_Sign_Notarize bool
}

func WithEnabled_Code_Sign_Notarize(enabled bool) func(*GithubActionGenerator) {
	return func(g *GithubActionGenerator) {
		g.Enabled_Code_Sign_Notarize = enabled
	}
}

func (gg *GithubActionGenerator) Generate() error {
	te := template.NewEngine()
	defaultFs := fs.Get()

	err := defaultFs.MkdirAll(".github/workflows")
	if err != nil {
		return err
	}
	logrus.Debug("Creating \".github/workflows\" folder")

	workflowFolder := viper.GetString("workflow.folder")
	if workflowFolder == "" {
		workflowFolder = ".workflow"
	}

	// generate ci.yml
	{
		m, err := te.Execute("ci.yml", map[string]interface{}{
			"WorkflowFolder": workflowFolder,
		})
		if err != nil {
			return err
		}

		err = fs.NewDefaultFs(".github/workflows").WriteFile("ci.yml", m, viper.GetBool("ak_force"))
		if err != nil {
			return err
		}
		logrus.Debugf("generating ci.yml")
	}

	// generate release.yml
	{
		m, err := te.Execute("release.yml", map[string]interface{}{
			"WorkflowFolder":  workflowFolder,
			"EnabledCodeSign": gg.Enabled_Code_Sign_Notarize,
		})
		if err != nil {
			return err
		}

		err = fs.NewDefaultFs(".github/workflows").WriteFile("release.yml", m, viper.GetBool("ak_force"))
		if err != nil {
			return err
		}
		logrus.Debugf("generating release.yml")
	}

	return nil
}

func NewGithubActionGenerator(options ...func(*GithubActionGenerator)) *GithubActionGenerator {
	generator := &GithubActionGenerator{}

	for _, o := range options {
		o(generator)
	}

	return generator
}
