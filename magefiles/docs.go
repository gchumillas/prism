//go:build mage

package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Docs mg.Namespace

// Start stars doc server.
func (Docs) Start() error {
	return sh.RunV("pkgsite")
}
