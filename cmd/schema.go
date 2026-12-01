package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type commandSchema struct {
	Command     string          `json:"command"`
	Usage       string          `json:"usage"`
	Summary     string          `json:"summary"`
	Description string          `json:"description,omitempty"`
	Examples    string          `json:"examples,omitempty"`
	Effect      string          `json:"effect,omitempty"`
	Flags       []flagSchema    `json:"flags"`
	Commands    []commandSchema `json:"commands,omitempty"`
}

type flagSchema struct {
	EffectWhenTrue string `json:"effect_when_true,omitempty"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Default        string `json:"default"`
	Required       bool   `json:"required"`
	Description    string `json:"description"`
}

// describeCommand covers the whole subtree, so one call to
// `spoti --help --json` returns the complete command contract.
func describeCommand(cmd *cobra.Command) commandSchema {
	schema := commandSchema{
		Command:     cmd.CommandPath(),
		Usage:       cmd.UseLine(),
		Summary:     cmd.Short,
		Description: cmd.Long,
		Examples:    cmd.Example,
		Effect:      effectOf(cmd),
		Flags:       []flagSchema{},
	}
	visit := func(f *pflag.Flag) {
		if f.Name == "help" || f.Name == "version" {
			return
		}
		_, required := f.Annotations[cobra.BashCompOneRequiredFlag]
		flag := flagSchema{Name: f.Name, Type: f.Value.Type(), Default: f.DefValue, Required: required, Description: f.Usage}
		if f.Name == "current" && commandEffect(cmd, true) != commandEffect(cmd, false) {
			flag.EffectWhenTrue = commandEffect(cmd, true)
		}
		schema.Flags = append(schema.Flags, flag)
	}
	cmd.LocalFlags().VisitAll(visit)
	cmd.InheritedFlags().VisitAll(visit)
	for _, sub := range cmd.Commands() {
		if !sub.Hidden {
			schema.Commands = append(schema.Commands, describeCommand(sub))
		}
	}
	return schema
}
