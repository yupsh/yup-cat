// Package program describes the program yup-cat, which writes files to the standard output.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-cat"
)

const synopsis = `cat [OPTION]... [FILE]...

Concatenate FILE(s) to standard output.
With no FILE, or when FILE is -, read standard input.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "cat",
		Summary:  "concatenate files and print on the standard output",
		Synopsis: synopsis,
		Build:    cli.Filter(command.Cat),
		Flags: []cli.Flag[command.Settings]{
			cli.Bool("number", "n", "number all output lines", command.CatNumberLines),
			cli.Bool("number-nonblank", "b", "number nonempty output lines, overrides -n", command.CatNumberNonBlank),
		},
	}
}
