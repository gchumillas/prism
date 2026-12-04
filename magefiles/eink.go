//go:build mage

package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Eink mg.Namespace

func gitCurBranch() (name string, err error) {
	return sh.Output("git", "branch", "--show-current")
}

func gitSwitch(branchName string) error {
	return sh.Run("git", "switch", "--end-of-options", branchName)
}

func testExists(pkg, testName string) bool {
	out, err := sh.Output("go", "test", pkg, "-list=^"+testName+"$")
	if err != nil {
		panic(err)
	}
	return strings.HasPrefix(out, testName)
}

func benchCompile(pkg string) error {
	env := map[string]string{"GOOS": "linux", "GOARCH": "arm", "GOARM": "7", "CGO_ENABLED": "0"}
	return sh.RunWith(env, "go", "test", pkg, "-c", "-o", "prism_bench")
}

func benchShip() error {
	if err := sh.Run("scp", "prism_bench", "rm2:/home/root/"); err != nil {
		return err
	}
	if err := sh.Run("ssh", "rm2", "chmod", "+x", "/home/root/prism_bench"); err != nil {
		return err
	}
	return sh.Run("rm", "prism_bench")
}

func benchRun(name, outFile string) error {
	out, err := sh.Output("ssh", "rm2", "./prism_bench", "-test.bench=^"+name+"$", "-test.benchmem", "-test.count=6", "-test.run=^$")
	if err != nil {
		return err
	}
	return os.WriteFile(outFile, []byte(out+"\n"), 0o644)
}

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

func (Eink) Run_benchCompare(pkg, benchName string) error {
	curBranch, err := gitCurBranch()
	if err != nil {
		return err
	}
	if curBranch == "" {
		return errors.New("cannot compare benchmarks from detached HEAD")
	}
	if curBranch == "main" {
		return errors.New("already in main branch")
	}

	status, err := sh.Output("git", "status", "--porcelain")
	if err != nil {
		return err
	}
	if strings.TrimSpace(status) != "" {
		return errors.New("benchmark comparison requires a clean working tree")
	}

	mg.Deps(Server.Start)
	defer mg.SerialDeps(Server.Stop, Front.Start)
	defer gitSwitch(curBranch)
	branches := []string{"main", curBranch}
	for i, branch := range branches {
		if err := gitSwitch(branch); err != nil {
			return err
		}
		if !testExists(pkg, benchName) {
			return fmt.Errorf("branch %s: test not found: %s/%s", branch, pkg, benchName)
		}
		if err := benchCompile(pkg); err != nil {
			return err
		}
		if err := benchShip(); err != nil {
			return err
		}
		if err := benchRun(benchName, fmt.Sprintf("%d.out", i)); err != nil {
			return err
		}
	}

	out, err := sh.Output("benchstat", "0.out", "1.out")
	fmt.Fprintln(os.Stdout, out)
	return err
}
