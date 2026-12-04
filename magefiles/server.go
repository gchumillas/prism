//go:build mage

package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Server mg.Namespace

func (Server) Start() (err error) {
	if err := sh.RunV("ssh", "rm2", "systemctl", "is-active", "--quiet", "rm2fb"); err == nil {
		return nil
	}
	mg.Deps(Front.Stop)
	return sh.RunV("ssh", "rm2", "systemd-run", "--collect", "--unit=rm2fb", "/home/root/rm2fb_server_swtcon")
}

func (Server) Stop() error {
	return sh.RunV("ssh", "rm2",
		"systemctl stop rm2fb 2>/dev/null;"+
			" killall rm2fb_server_swtcon 2>/dev/null; true")
}
