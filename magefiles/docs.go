//go:build mage

package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Doc mg.Namespace

// Start stars doc server.
func (Doc) Start() error {
	return sh.RunV("pkgsite")
}
