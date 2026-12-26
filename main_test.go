package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"two": "x y\n",
		"s1":  "a 1\nb 2\n",
		"s2":  "a 9\nc 8\n",
	}, []clitest.Case{
		{Stdin: stdin, Stdout: "b\na\n"},
		{Args: []string{"one", "-", "two"}, Stdin: stdin, Stdout: "b 2\na 10\na 10\nC 1\nb\na\nx y\n"},
		{
			Args: []string{
				"-n",
				"s1",
				"s2",
			}, Stdin: stdin, Stdout: "     1\ta 1\n     2\tb 2\n     3\ta 9\n     4\tc 8\n",
		},
		{Args: []string{"-b", "s1"}, Stdin: stdin, Stdout: "     1\ta 1\n     2\tb 2\n"},
		{
			Args: []string{
				"one",
				"none",
				"two",
			}, Stdin: stdin, Stdout: "b 2\na 10\na 10\nC 1\nx y\n", Stderr: "none", Status: 1,
		},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
