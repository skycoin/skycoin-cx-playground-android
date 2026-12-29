package cxrun

import (
	"fmt"

	constants "github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	cxast "github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	actions "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// Constant codes for the app package, clear of the ranges skycoin-cx uses.
const constBase = 0x7F000000

type handler = cxast.OpcodeGoFunction

// appRegister registers the functions and constants of the app package.
func appRegister() error {
	const rgba = " f32 f32 f32 f32"
	library := extension.Library{}
	fn := func(name string, h handler, inputs, outputs string) {
		library.LibraryFunctions = append(library.LibraryFunctions, extension.Function{
			FunctionName: "app." + name, FunctionInputs: inputs, FunctionOutputs: outputs, FunctionRun: h,
		})
	}

	fn("ScreenSize", opScreenSize, "", "i32 i32")
	fn("Clear", opClear, "f32 f32 f32", "")
	fn("Rect", opRect, "f32 f32 f32 f32"+rgba, "")
	fn("Circle", opCircle, "f32 f32 f32"+rgba, "")
	fn("Line", opLine, "f32 f32 f32 f32 f32"+rgba, "")
	fn("Tri", opTri, "f32 f32 f32 f32 f32 f32"+rgba, "")
	fn("Text", opText, "str f32 f32 f32"+rgba, "")
	fn("Frame", opFrame, "", "")
	fn("PollEvent", opPollEvent, "", "i32 f32 f32 i32")
	fn("ShowKeyboard", opShowKeyboard, "", "")
	fn("HideKeyboard", opHideKeyboard, "", "")
	fn("ShouldClose", opShouldClose, "", "bool")
	fn("Rune", opRune, "i32", "str")
	fn("CellSize", opCellSize, "", "f32 f32")
	fn("NetDial", opNetDial, "str str", "i32 str")
	fn("NetSend", opNetSend, "i32 str", "str")
	fn("NetRecv", opNetRecv, "i32 i32", "str str")
	fn("NetClose", opNetClose, "i32", "")
	fn("ProgramFile", opProgramFile, "str []ui8", "bool")
	fn("ProgramSigner", opProgramSigner, "str bool", "bool")
	fn("ModelRequest", opModelRequest, "str", "i32 str")
	if err := extension.LibraryRegister(library); err != nil {
		return err
	}

	for i, c := range []struct {
		name string
		v    int32
	}{
		{"NONE", EvNone},
		{"TOUCH_DOWN", EvTouchDown},
		{"TOUCH_MOVE", EvTouchMove},
		{"TOUCH_UP", EvTouchUp},
		{"KEY", EvKey},
		{"RESIZE", EvResize},
		{"KEY_BACKSPACE", KeyBackspace},
		{"KEY_ENTER", KeyEnter},
	} {
		actions.ConstI32Add(constBase+i, constants.CXBuiltinName("app."+c.name), c.v)
	}
	return nil
}

func color(p *cxast.CXProgram, in []cxast.CXValue, c *Cmd) {
	c.R, c.G, c.B, c.A = in[0].F32Get(p), in[1].F32Get(p), in[2].F32Get(p), in[3].F32Get(p)
}

func shape(kind, n int) handler {
	return func(p *cxast.CXProgram, in []cxast.CXValue, _ []cxast.CXValue) {
		c := Cmd{Kind: kind}
		for i := 0; i < n; i++ {
			c.P[i] = in[i].F32Get(p)
		}
		color(p, in[n:], &c)
		if kind == CmdLine {
			c.Width = c.P[4]
		}
		cmds = append(cmds, c)
	}
}

var (
	opRect   = shape(CmdRect, 4)
	opCircle = shape(CmdCircle, 3)
	opLine   = shape(CmdLine, 5)
	opTri    = shape(CmdTri, 6)
)

func opScreenSize(p *cxast.CXProgram, _ []cxast.CXValue, out []cxast.CXValue) {
	w, h := host.Size()
	out[0].I32Set(p, int32(w))
	out[1].I32Set(p, int32(h))
}

func opClear(p *cxast.CXProgram, in []cxast.CXValue, _ []cxast.CXValue) {
	cmds = append(cmds[:0], Cmd{Kind: CmdClear, R: in[0].F32Get(p), G: in[1].F32Get(p), B: in[2].F32Get(p), A: 1})
}

func opText(p *cxast.CXProgram, in []cxast.CXValue, _ []cxast.CXValue) {
	c := Cmd{Kind: CmdText, Text: string(in[0].StrGet(p))}
	c.P[0], c.P[1], c.Width = in[1].F32Get(p), in[2].F32Get(p), in[3].F32Get(p)
	color(p, in[4:], &c)
	cmds = append(cmds, c)
}

func opFrame(*cxast.CXProgram, []cxast.CXValue, []cxast.CXValue) {
	frame := make([]Cmd, len(cmds))
	copy(frame, cmds)
	host.Frame(frame)
	cmds = cmds[:0]
}

func opPollEvent(p *cxast.CXProgram, _ []cxast.CXValue, out []cxast.CXValue) {
	e, _ := host.PollEvent()
	out[0].I32Set(p, int32(e.Kind))
	out[1].F32Set(p, e.X)
	out[2].F32Set(p, e.Y)
	out[3].I32Set(p, e.Code)
}

func opShowKeyboard(*cxast.CXProgram, []cxast.CXValue, []cxast.CXValue) { host.Keyboard(true) }
func opHideKeyboard(*cxast.CXProgram, []cxast.CXValue, []cxast.CXValue) { host.Keyboard(false) }

func opShouldClose(p *cxast.CXProgram, _ []cxast.CXValue, out []cxast.CXValue) {
	out[0].BoolSet(p, host.ShouldClose())
}

func opCellSize(p *cxast.CXProgram, _ []cxast.CXValue, out []cxast.CXValue) {
	w, h := host.CellSize()
	out[0].F32Set(p, w)
	out[1].F32Set(p, h)
}

// ExitError is returned when the program calls os.Exit, which ends the
// program instead of the process that runs it.
type ExitError struct{ Code int32 }

func (e *ExitError) Error() string { return fmt.Sprintf("os.Exit(%d)", e.Code) }

// opRune turns a key code into text. CX's sprintf has no %c.
func opRune(p *cxast.CXProgram, in []cxast.CXValue, out []cxast.CXValue) {
	out[0].StrBytesSet(p, []byte(string(rune(in[0].I32Get(p)))))
}

// programFile receives the files app.ProgramFile hands over during a run,
// Options.ProgramFile.
var programFile func(path string, data []byte) bool

// opProgramFile is app.ProgramFile(path str, data []ui8) (accepted bool): a
// loader program hands one verified file of the program the runner runs
// next. It is refused when the run has no Options.ProgramFile.
func opProgramFile(p *cxast.CXProgram, in []cxast.CXValue, out []cxast.CXValue) {
	accepted := false
	if programFile != nil {
		data := append([]byte(nil), cxast.SliceElementsGet(p, in[1].PtrGet(p), 1)...)
		accepted = programFile(string(in[0].StrGet(p)), data)
	}
	out[0].BoolSet(p, accepted)
}

// programSigner answers app.ProgramSigner during a run, Options.ProgramSigner.
var programSigner func(key string, trusted bool) bool

// opProgramSigner is app.ProgramSigner(key str, trusted bool) (run bool): a
// loader names the signer of the program it verified, before it hands any
// file over, and learns whether the program may run (D27). Without
// Options.ProgramSigner only a trusted key runs.
func opProgramSigner(p *cxast.CXProgram, in []cxast.CXValue, out []cxast.CXValue) {
	trusted := in[1].BoolGet(p)
	run := trusted
	if programSigner != nil {
		run = programSigner(string(in[0].StrGet(p)), trusted)
	}
	out[0].BoolSet(p, run)
}

// modelRequest answers app.ModelRequest during a run, Options.ModelRequest.
var modelRequest func(body string) (status int32, reply string)

// opModelRequest is app.ModelRequest(body str) (status i32, reply str): one
// model request with an Anthropic Messages body, which the host sends to the
// backend the user set. Status 0 means it failed or the run has no host for it.
func opModelRequest(p *cxast.CXProgram, in []cxast.CXValue, out []cxast.CXValue) {
	var status int32
	reply := ""
	if modelRequest != nil {
		status, reply = modelRequest(string(in[0].StrGet(p)))
	}
	out[0].I32Set(p, status)
	out[1].StrBytesSet(p, []byte(reply))
}
