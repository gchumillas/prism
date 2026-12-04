//go:build mage

package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Lint mg.Namespace

// Run runs the linter.
func (Lint) Run() error {
	return sh.RunV("golangci-lint", "run")
}

// Fix fixes style errors.
func (Lint) Fix() error {
	return sh.RunV("golangci-lint", "run", "--fix")
}
