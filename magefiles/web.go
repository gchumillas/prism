//go:build mage

package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Web mg.Namespace

// Build builds the app.
func (Web) Build() error {
	env := map[string]string{"GOOS": "js", "GOARCH": "wasm"}
	return sh.RunWithV(env, "go", "build", "-o", "docs/public/prism.wasm", "./cmd/prism")
}

// Start starts dev server.
func (Web) Start() error {
	return sh.RunV("npm", "run", "dev", "--prefix", "docs")
}
