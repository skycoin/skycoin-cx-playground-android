package cxrun

import (
	"bytes"
	"fmt"
	"io"
	"time"

	cxast "github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	actions "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	printer "github.com/skycoin/skycoin-cx/t4-cx-runtime-printer"
)

// Serialize compiles the .cx files in files, entry first, as RunWith does and
// returns the program serialized with its memory, uncompressed: the bytes
// that cx build appends to its core. Compiler messages go to the error.
func Serialize(files map[string][]byte, entry string) ([]byte, error) {
	var msgs bytes.Buffer
	var program []byte
	err := compileWith(files, entry, Options{}, nil, &msgs, func(prgrm *cxast.CXProgram) error {
		var err error
		program, err = cxast.CXProgramSerialize(prgrm, true, nil)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("%w\n%s", err, msgs.Bytes())
	}
	return program, nil
}

// RunIRWith loads a program that Serialize made and runs it on executor, with
// no parser involved.
func RunIRWith(program []byte, executor Executor, opts Options, h Host, out io.Writer) (elapsed time.Duration, err error) {
	defer runStart(opts, h)()
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("cx panic: %v", r)
		}
	}()
	cxast.ProgramMemoryRelease(actions.AST)
	prgrm, err := cxast.Deserialize(program, nil)
	if err != nil {
		return 0, err
	}
	printer.CompileErrorsRegister(prgrm)
	actions.AST = prgrm
	// The serialized program carries the libraries enabled when it was
	// built. The run decides instead.
	fileSystemClose, err := optionsApply(prgrm, opts, out)
	if err != nil {
		return 0, err
	}
	defer fileSystemClose()
	return runCompiledOn(prgrm, executor, opts.Args)
}
