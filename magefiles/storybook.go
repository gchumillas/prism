//go:build mage

package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Sb mg.Namespace

// Build builds storybook.
func (Sb) Build() error {
	env := map[string]string{"GOOS": "js", "GOARCH": "wasm"}
	return sh.RunWithV(env, "go", "build", "-o", "docs/public/storybook.wasm", "./cmd/storybook")
}

// Start starts storybook.
func (Sb) Start() error {
	return sh.RunV("npm", "run", "storybook", "--prefix", "docs")
}
