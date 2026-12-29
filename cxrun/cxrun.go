// Package cxrun compiles and runs CX programs one after another in the same
// process and gives them the "app" package: a display list, an event queue
// and the soft keyboard, implemented by a Host.
package cxrun

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t2-cx-host-sandboxfiles"
	constants "github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	cxast "github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	actions "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	cxparsing "github.com/skycoin/skycoin-cx/t6-cx-compiler-parsing"
	"github.com/skycoin/skycoin-cx/t7-cx-command-embedding"
)

// Event kinds seen by CX through app.PollEvent.
const (
	EvNone = iota
	EvTouchDown
	EvTouchMove
	EvTouchUp
	EvKey
	EvResize
)

// Codes of EvKey events for keys that have no rune.
const (
	KeyBackspace = 8
	KeyEnter     = 10
)

// Event is one input event, in pixels relative to the program's canvas.
type Event struct {
	Kind int
	X, Y float32
	Code int32
}

// Cmd kinds in a display list.
const (
	CmdClear = iota
	CmdRect
	CmdCircle
	CmdLine
	CmdTri
	CmdText
)

// Cmd is one drawing command. Coordinates are canvas pixels.
type Cmd struct {
	Kind       int
	P          [6]float32
	Width      float32
	Text       string
	R, G, B, A float32
}

// Host is what a running program draws to and reads input from.
type Host interface {
	// Size is the canvas size in pixels.
	Size() (w, h int)
	// Frame shows the display list and returns once it is on screen.
	Frame(cmds []Cmd)
	// PollEvent returns the next queued event.
	PollEvent() (Event, bool)
	// Keyboard shows or hides the soft keyboard.
	Keyboard(show bool)
	// ShouldClose reports that the user asked to leave the program.
	ShouldClose() bool
	// CellSize is the size in pixels of one character of the monospaced
	// app font, the cell of a terminal grid.
	CellSize() (w, h float32)
}

var (
	runMu sync.Mutex
	host  Host
	cmds  []Cmd
)

func init() {
	embedding.LibrariesPrepare()
	if err := appRegister(); err != nil {
		panic(err)
	}
}

// ErrCompile is returned when the sources do not compile. The compiler's
// messages are in the output.
var ErrCompile = errors.New("compilation failed")

// ErrRuntime is returned when the program stops on a runtime error, which is
// in the output.
var ErrRuntime = errors.New("runtime error")

var errNetRecordAndReplay = errors.New("NetRecord and NetReplay cannot both be set")

// Run compiles the .cx files in files, entry first, and runs main on the old
// executor. Program output, including compiler errors, is written to out.
// Only one program runs at a time.
func Run(files map[string][]byte, entry string, h Host, out io.Writer) error {
	_, err := RunOn(files, entry, ExecutorOld, h, out)
	return err
}

// Options are the optional settings of a run.
type Options struct {
	// Args is the program's os.Args, as the ++ arguments of cx.
	Args []string
	// Dir is the sandbox root that the program's file operations resolve
	// against. Empty leaves the program without one.
	Dir string
	// Stderr receives the program's standard error. Nil sends it to the
	// output with standard output.
	Stderr io.Writer
	// Libraries names the system libraries the program may call, from
	// LibrariesAll. A call into another one stops the program with
	// CX_RUNTIME_LIBRARY_DISABLED.
	Libraries []string
	// NetRecord writes every net update of the run to this replay record,
	// as cx --net-record. NetReplay runs from such a record and opens no
	// socket, as cx --net-replay. See docs/Networking.md of skycoin-cx.
	NetRecord, NetReplay string
	// ProgramFile receives each file a loader program hands over with
	// app.ProgramFile, see docs/ProgramDistribution.md. Nil refuses them.
	ProgramFile func(path string, data []byte) bool
	// ProgramSigner answers app.ProgramSigner: whether the program a loader
	// verified, signed by key in hex, may run. trusted says the key is in the
	// loader's trusted list. Nil runs trusted keys only (D27).
	ProgramSigner func(key string, trusted bool) bool
	// ModelRequest answers app.ModelRequest with the status and reply of one
	// model request. Nil answers status 0.
	ModelRequest func(body string) (status int32, reply string)
	// Stdin is what os.InputLineRead and read() take lines from. Nil gives
	// the program an empty input.
	Stdin io.Reader
}

// RunWith is Run with options.
func RunWith(files map[string][]byte, entry string, opts Options, h Host, out io.Writer) error {
	_, err := runOn(files, entry, ExecutorOld, opts, h, out)
	return err
}

// RunOn is Run on executor. It returns how long main ran, compile time
// excluded. h may be nil for a program that does not use the app package.
func RunOn(files map[string][]byte, entry string, executor Executor, h Host, out io.Writer) (elapsed time.Duration, err error) {
	return runOn(files, entry, executor, Options{}, h, out)
}

func runOn(files map[string][]byte, entry string, executor Executor, opts Options, h Host, out io.Writer) (elapsed time.Duration, err error) {
	err = compileWith(files, entry, opts, h, out, func(prgrm *cxast.CXProgram) error {
		elapsed, err = runCompiledOn(prgrm, executor, opts.Args)
		return err
	})
	return elapsed, err
}

// runStart takes the turn of a run and sets what the app package reads. The
// returned function gives both back.
func runStart(opts Options, h Host) (end func()) {
	runMu.Lock()
	host, cmds, programFile, programSigner, modelRequest = h, cmds[:0], opts.ProgramFile, opts.ProgramSigner, opts.ModelRequest
	clear(appConns)
	return func() {
		host, programFile, programSigner, modelRequest = nil, nil, nil, nil
		clear(appConns)
		runMu.Unlock()
	}
}

// optionsApply gives prgrm the writers, input, libraries, net source and file
// system of a run. The returned function closes the file system.
func optionsApply(prgrm *cxast.CXProgram, opts Options, out io.Writer) (fileSystemClose func(), err error) {
	prgrm.ProgramStdoutWriter, prgrm.ProgramStderrWriter = out, opts.Stderr
	if opts.Stderr == nil {
		prgrm.ProgramStderrWriter = out
	}
	stdin := opts.Stdin
	if stdin == nil {
		stdin = strings.NewReader("")
	}
	prgrm.ProgramStdinInit(stdin)
	if prgrm.ProgramLibrariesEnabled, err = librariesEnabled(opts.Libraries); err != nil {
		return nil, err
	}
	if prgrm.CxRunState.CxRunStateNetSource, err = netSource(opts); err != nil {
		return nil, err
	}
	if opts.Dir == "" {
		return func() {}, nil
	}
	root, err := hostpath.SandboxRootNew(opts.Dir)
	if err != nil {
		return nil, err
	}
	fileSystem, fileError := sandboxfiles.FileSystemOsOpen(root)
	if fileError != nil {
		return nil, errors.New(string(fileError.FileErrorText))
	}
	prgrm.ProgramFileSystem = fileSystem
	return func() { sandboxfiles.FileSystemClose(fileSystem) }, nil
}

// compileWith compiles the .cx files in files, entry first, with output going
// to out, and then calls then with the program.
func compileWith(files map[string][]byte, entry string, opts Options, h Host, out io.Writer, then func(*cxast.CXProgram) error) (err error) {
	defer runStart(opts, h)()

	names := make([]string, 0, len(files))
	for n := range files {
		if strings.HasSuffix(n, ".cx") && n != entry {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	if _, ok := files[entry]; ok {
		names = append([]string{entry}, names...)
	}
	if len(names) == 0 {
		return errors.New("no .cx files")
	}
	srcs := make([]string, len(names))
	paths := make([]cxast.CXSourceFilePathText, len(names))
	for i, n := range names {
		srcs[i], paths[i] = string(files[n]), cxast.CXSourceFilePathText(n)
	}

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("cx panic: %v", r)
		}
	}()

	// The last program leaves its memory to the next, so a load does not
	// allocate the heap cap again.
	cxast.ProgramMemoryRelease(actions.AST)
	prgrm := embedding.ProgramNew()
	fileSystemClose, err := optionsApply(prgrm, opts, out)
	if err != nil {
		return err
	}
	defer fileSystemClose()
	embedding.CompilerStateReset(prgrm)
	if err := cxparsing.SourceStringsParse(srcs, paths); err != nil {
		return ErrCompile
	}
	if _, err := prgrm.FunctionGet(prgrm.CXProgramNameIntern(constants.MainFunction), prgrm.CxIrState.CxIrStateNameMain); err != nil {
		return errors.New("no main function in package main")
	}
	if err := cxparsing.SysInitFunctionAdd(prgrm); err != nil {
		return err
	}
	return then(prgrm)
}
