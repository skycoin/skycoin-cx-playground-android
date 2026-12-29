package cxrun

import (
	"fmt"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	constants "github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// LibrariesAll names every system library of skycoin-cx, such as file, net and
// osproc, see constants.LibraryTable.
func LibrariesAll() []string {
	names := make([]string, 0, len(constants.LibraryTable))
	for _, library := range constants.LibraryTable {
		names = append(names, string(library.LibraryName))
	}
	return names
}

// librariesEnabled turns library names into the per library flags of
// CXProgram.ProgramLibrariesEnabled.
func librariesEnabled(names []string) (enabled [constants.LibraryCount]bool, err error) {
	for _, name := range names {
		library, found := constants.LibraryByName(syspackages.PackageLibraryName(name))
		if !found {
			return enabled, fmt.Errorf("unknown system library %q, the libraries are %v", name, LibrariesAll())
		}
		enabled[library.LibraryCode] = true
	}
	return enabled, nil
}
