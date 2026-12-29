package test

import "github.com/davecgh/go-spew/spew"

var Dumper = spew.ConfigState{
	Indent:                  "   ",
	SortKeys:                true,
	DisablePointerAddresses: true,
	DisableCapacities:       true,
	SpewKeys:                true,
}

func Dump(a ...any) { Dumper.Dump(a) }
