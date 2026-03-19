package cli

import (
	"go-skeleton/cmd/cli/archanalyser"
	"go-skeleton/cmd/cli/generator"

	"github.com/spf13/cobra"
)

type Cli struct {
	Cmd *cobra.Command
}

func NewCli(cmd *cobra.Command) *Cli {
	return &Cli{
		Cmd: cmd,
	}
}

func (c *Cli) Start() {
	generatorInstance := generator.NewGenerator()
	generatorInstance.DeclareCommands(c.Cmd)
	generatorInstance.DeclareDomainCreatorFromSql(c.Cmd)
	archAnalyserInstance := archanalyser.NewArchAnalyser()
	archAnalyserInstance.DeclareCommands(c.Cmd)
}
