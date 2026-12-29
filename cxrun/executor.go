package cxrun

import (
	"errors"
	"fmt"
	"time"

	types "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	netbatch "github.com/skycoin/skycoin-cx/t1-cx-core-networkbatch"
	cxast "github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

// Executor names the loop a program runs on, as the cx --executor flag does.
type Executor string

const (
	// ExecutorOld is the tree walking interpreter, the only one that has the
	// app package.
	ExecutorOld Executor = "old"
	// ExecutorVm is the register vm. It accepts a program only when every
	// function lowers to it.
	ExecutorVm Executor = "vm"
	// ExecutorAuto runs a program on the vm when every function lowers to it
	// and on the old executor otherwise, as cx --executor=auto does.
	ExecutorAuto Executor = "auto"
)

// ErrVmRejected is returned when the vm does not accept a program. The reason
// is in the output.
var ErrVmRejected = errors.New("vm does not accept the program")

// runCompiledOn runs prgrm on executor and returns the time the run took,
// compile time excluded.
func runCompiledOn(prgrm *cxast.CXProgram, executor Executor, args []string) (time.Duration, error) {
	switch executor {
	case "":
		executor = ExecutorOld
	case ExecutorOld, ExecutorVm, ExecutorAuto:
	default:
		return 0, fmt.Errorf("unknown executor %q", executor)
	}
	plan := programrun.ExecutorRunPlanBuild(prgrm, cxast.CompileTargetExecutorName(executor))
	if plan.ExecutorRunPlanEnded {
		if executor == ExecutorVm && plan.ExecutorRunPlanExitCode == types.CXRuntimeNotImplemented {
			return 0, ErrVmRejected
		}
		return 0, ErrRuntime
	}
	// The app.Net calls need the net runtime also when the net library is off.
	if prgrm.ProgramNet == nil {
		source := prgrm.CxRunState.CxRunStateNetSource
		net, err := netbatch.NetRunStart(source.NetSourceMode, source.NetSourceRecordFile)
		if err != nil {
			return 0, err
		}
		prgrm.ProgramNet = net
	}
	started := time.Now()
	code := programrun.ExecutorRunPlanRun(prgrm, &plan, args)
	elapsed := time.Since(started)
	switch {
	case prgrm.ProgramExitCalled:
		return elapsed, &ExitError{Code: code}
	case code == types.CXSuccess, code == types.CXAssert:
		// A failed assert is in the output, and the program went on after it.
		return elapsed, nil
	}
	return elapsed, ErrRuntime
}
