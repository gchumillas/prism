//go:build mage

package main

var Aliases = map[string]any{
	"Lint": Lint.Run,
	"Test": Test.Run,
	"Doc":  Docs.Start,
}
