//go:build mage

package main

import (
	"os"
	"os/exec"
	"strings"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Eink mg.Namespace

func (Eink) Build() error {
	env := map[string]string{"GOOS": "linux", "GOARCH": "arm", "GOARM": "7", "CGO_ENABLED": "0"}
	return sh.RunWithV(env, "go", "build", "-o", "prism", "./cmd/prism")
}

func (Eink) Ship() error {
	if err := sh.RunV("scp", "./prism", "rm2:/home/root/"); err != nil {
		return err
	}
	return sh.RunV("ssh", "rm2", "chmod", "+x", "/home/root/prism")
}

func (Eink) Run() error {
	mg.Deps(Server.Start)
	return sh.RunV("ssh", "-t", "rm2", "./prism")
}

// Deploy builds, ships and runs the app on the table.
func (Eink) Deploy() {
	mg.SerialDeps(Eink.Build, Eink.Ship, Eink.Run)
}

func (Eink) Run_bench(pkg, testName string) error {
	// build
	env := map[string]string{"GOOS": "linux", "GOARCH": "arm", "GOARM": "7", "CGO_ENABLED": "0"}
	if err := sh.RunWithV(env, "go", "test", "-c", "-o", "prism_bench", pkg); err != nil {
		return err
	}

	// ship
	if err := sh.Run("scp", "prism_bench", "rm2:/home/root/"); err != nil {
		return err
	}
	if err := sh.Run("ssh", "rm2", "chmod", "+x", "/home/root/prism_bench"); err != nil {
		return err
	}
	if err := sh.Run("rm", "prism_bench"); err != nil {
		return err
	}

	// run on tablet
	mg.Deps(Server.Start)
	defer mg.SerialDeps(Server.Stop, Front.Start)
	return sh.RunV("ssh", "rm2", "./prism_bench", "-test.bench='^"+testName+"$'", "-test.run='^$'")
}

func (Eink) Run_benchstat(pkg, testName string) error {
	// build
	env := map[string]string{"GOOS": "linux", "GOARCH": "arm", "GOARM": "7", "CGO_ENABLED": "0"}
	if err := sh.RunWithV(env, "go", "test", "-c", "-o", "prism_bench", pkg); err != nil {
		return err
	}

	// ship
	if err := sh.Run("scp", "prism_bench", "rm2:/home/root/"); err != nil {
		return err
	}
	if err := sh.Run("ssh", "rm2", "chmod", "+x", "/home/root/prism_bench"); err != nil {
		return err
	}
	if err := sh.Run("rm", "prism_bench"); err != nil {
		return err
	}

	// current branch
	currentBranch, err := sh.Output("git", "branch", "--show-current")
	if err != nil {
		return err
	}
	currentBranch = strings.TrimSpace(currentBranch)
	defer func() { _ = sh.Run("git", "checkout", currentBranch) }()

	mg.Deps(Server.Start)
	defer mg.SerialDeps(Server.Stop, Front.Start)

	// execute the test in the main branch
	if err := sh.Run("git", "checkout", "main"); err != nil {
		return err
	}
	if err := runBenchmarkToFile(testName, "before.out"); err != nil {
		return err
	}

	// execute the test in the current branch
	if err := sh.Run("git", "checkout", currentBranch); err != nil {
		return err
	}
	if err := runBenchmarkToFile(testName, "after.out"); err != nil {
		return err
	}

	return sh.RunV("benchstat", "before.out", "after.out")
}

func runBenchmarkToFile(benchName, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	cmd := exec.Command(
		"ssh", "rm2", "./prism_bench",
		"-test.bench='^"+benchName+"$'", "-test.run='^$'",
		"-test.benchmem", "-test.count=10",
	)
	cmd.Stdout = f
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
