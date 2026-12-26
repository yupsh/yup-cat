// Command yup-cat writes files to the standard output.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-cat"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `cat [OPTION]... [FILE]...

Concatenate FILE(s) to standard output.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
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

func main() { cli.Main(program(), version, cli.ThisProcess()) }
