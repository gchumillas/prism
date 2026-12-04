//go:build mage

package main

import "github.com/magefile/mage/sh"

// Setup prepares dev env.
func Setup() error {
	return sh.Run("git", "config", "core.hooksPath", ".githooks")
}
