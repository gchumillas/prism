//go:build mage

package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Front mg.Namespace

// Start starts Xochitl (the default front app)
func (Front) Start() error {
	mg.Deps(Server.Stop)
	return sh.RunV("ssh", "rm2", "systemctl", "start", "xochitl")
}

func (Front) Stop() error {
	return sh.RunV("ssh", "rm2", "systemctl", "stop", "xochitl")
}
