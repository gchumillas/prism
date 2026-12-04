//go:build mage

package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Test mg.Namespace

// Run runs the tests.
func (Test) Run() error {
	return sh.RunV("go", "test", "./...")
}

func (Test) Regression() error {
	return sh.RunV("go", "test", "./...", "-tags=regression")
}
