package our

import (
	"fmt"

	"github.com/Bruoche/book-compiler/pkg/chars"
	"github.com/Bruoche/book-compiler/pkg/parser"
)

var Root = parser.Make(
	"root",
	parser.Pass[Empty],
)

var If = parser.Keyword(
	"if",
	"if",
	func(keyword string, i int, e Empty) Subject {
		return Subject{
			name: keyword[:i],
		}
	},
	func(e Empty) (Empty, parser.Compilable) {
		return e, nil
	},
)

var IfAbort = parser.Make(
	"if_prefixed_subject",
	func(_ Empty, char byte) (Subject, parser.Compilable) {
		return Subject{
			name: If.Keyword() + string(char),
		}, nil
	},
)

type EmptyReciever struct {
	v ValDeclaration
	T parser.Type
}

var _ AssignationReciever = &EmptyReciever{}
var _ parser.Val = &EmptyReciever{}

func (EmptyReciever) Declare(*parser.Stack) (declared []string, assign []string, err error) {
	return declared, assign, fmt.Errorf("Empty reciever cannot be declared on it's own, it is a raw value to be assigned.")
}
func (e EmptyReciever) GetVal() ValDeclaration {
	return e.v
}
func (e *EmptyReciever) Assign(v ValDeclaration) {
	e.v = v
}
func (e *EmptyReciever) SetType(T parser.Type) {
	e.T = T
}
func (e EmptyReciever) Type() parser.Type {
	return e.T
}
func (e EmptyReciever) Signature() (string, error) {
	return e.T.Recieve(e.v)
}

var IfCondition = parser.MakeRecursive(
	"if_condition",
	func(e Empty, char byte) (AssignationReciever, *IfConditionVal) {
		return &EmptyReciever{}, &IfConditionVal{}
	},
)

var IfReady = parser.Make(
	"if_condition_done",
	func(r *parser.Recursion, char byte) (*IfConditionVal, parser.Compilable) {
		condition, _ := r.Obj.(*IfConditionVal)
		return condition, nil
	},
)

var IfInstructions = parser.MakeRecursive(
	"if_instructions",
	func(c *IfConditionVal, char byte) (Empty, *IfStatement) {
		return Empty{}, &IfStatement{
			condition: c.condition,
		}
	},
)

var IfDone = parser.Make(
	"if_done",
	func(r *parser.Recursion, char byte) (Empty, parser.Compilable) {
		compilable, _ := r.Obj.(*IfStatement)
		return Empty{}, compilable
	},
)

var ProcedureCall = parser.Make(
	"prep_call_func",
	parser.Pass[Empty],
)

var startCallFunc = parser.Make(
	"start_call_func",
	func(_ Empty, char byte) (ProcCall, parser.Compilable) {
		return ProcCall{
			args:    []Arg{},
			name:    string(char),
			valUsed: false,
		}, nil
	},
)

var callFunc = parser.Make(
	"call_func",
	func(f ProcCall, char byte) (ProcCall, parser.Compilable) {
		f.name += string(char)
		return f, nil
	},
)

var readyCallArg = parser.Make(
	"call_func_prep_arg",
	parser.Pass[ProcCall],
)

var wantCallArg = parser.Make(
	"call_func_new_arg_expected",
	parser.Pass[ProcCall],
)

var addStrArg = parser.Make(
	"call_func_arg_raw_str",
	func(f ProcCall, char byte) (ProcCall, parser.Compilable) {
		f.args = append(f.args, &rawVal{
			def: "",
			T:   RawString,
		})
		return f, nil
	},
)

var addVarArg = parser.Make(
	"call_func_new_arg",
	func(f ProcCall, char byte) (ProcCall, parser.Compilable) {
		f.args = append(f.args, &varVal{
			string(char),
		})
		return f, nil
	},
)

func addCharToArg(f ProcCall, char byte) (ProcCall, parser.Compilable) {
	last := len(f.args) - 1
	f.args[last].Add(char)
	return f, nil
}

var writeArg = parser.Make(
	"call_func_arg",
	addCharToArg,
)

var writeStrArg = parser.Make(
	"call_func_arg_str",
	addCharToArg,
)

var endStrArg = parser.Make(
	"call_func_arg_done",
	parser.Pass[ProcCall],
)

var endCall = parser.Make(
	"end_func_call",
	func(f ProcCall, char byte) (Empty, parser.Compilable) {
		return Empty{}, f
	},
)

type Subject struct {
	name string
}

var startInstruction = parser.Make(
	"start_instruction",
	func(_ Empty, char byte) (Subject, parser.Compilable) {
		return Subject{
			name: string(char),
		}, nil
	},
)
var subject = parser.Make(
	"instruction_subject",
	func(s Subject, char byte) (Subject, parser.Compilable) {
		s.name = s.name + string(char)
		return s, nil
	},
)
var subjectDone = parser.Make(
	"action_expected",
	parser.Pass[Subject],
)
var startDef = parser.Make(
	"prep_define_var",
	parser.Pass[Subject],
)
var startDefinedVar = parser.Make(
	"define_with_val",
	func(s Subject, char byte) (AssignationReciever, parser.Compilable) {
		return &VarDef{
			Name: s.name,
		}, nil
	},
)
var assignVal = parser.Make(
	"assign_val",
	func(s Subject, char byte) (AssignationReciever, parser.Compilable) {
		return &Assignation{
			targetName: s.name,
		}, nil
	},
)

var Hashtag = parser.Make(
	"hashtag",
	parser.Pass[Empty],
)
var comment = parser.Make(
	"comment",
	parser.Pass[Empty],
)

var cReadyStart = parser.Make(
	"c_declaration_prep",
	parser.Pass[Empty],
)
var cStart = parser.Make(
	"c_declaration_start",
	func(Empty, byte) (CCode, parser.Compilable) {
		return CCode(""), nil
	},
)

var defProcArgless = parser.Make(
	"def_func_noarg",
	func(s Subject, char byte) (*FunctionDeclaration, parser.Compilable) {
		return DeclareFunc(s.name), nil
	},
)

// TODO returns
var addReturn = parser.Make(
	"def_func_def_return",
	func(s *FunctionDeclaration, char byte) (*FunctionDeclaration, parser.Compilable) {
		s.returnType += string(char)
		return s, nil
	},
)

var defProcSecondArg = parser.Make(
	"def_func_second_arg",
	func(s DualSubject, char byte) (*FunctionDeclaration, parser.Compilable) {
		return DeclareFunc(s.first,
			ArgDeclaration{
				name: s.second,
				T:    "",
			},
			ArgDeclaration{
				name: "",
				T:    "",
			},
		), nil
	},
)

var defProcSingleArg = parser.Make(
	"def_func_single_arg",
	func(s DualSubject, char byte) (*FunctionDeclaration, parser.Compilable) {
		return DeclareFunc(s.first,
			ArgDeclaration{
				name: s.second,
				T:    "",
			},
		), nil
	},
)

var defAddArg = parser.Make(
	"def_func_add_arg",
	func(s *FunctionDeclaration, char byte) (*FunctionDeclaration, parser.Compilable) {
		s.args = append(s.args, ArgDeclaration{
			name: "",
			T:    "",
		})
		return s, nil
	},
)

var defArg = parser.Make(
	"def_func_arg",
	func(s *FunctionDeclaration, char byte) (*FunctionDeclaration, parser.Compilable) {
		last := len(s.args) - 1
		s.args[last].name += string(char)
		return s, nil
	},
)

var defArgReadyType = parser.Make(
	"def_func_arg_expect_type",
	parser.Pass[*FunctionDeclaration],
)
var defArgType = parser.Make(
	"def_func_arg_type",
	func(s *FunctionDeclaration, char byte) (*FunctionDeclaration, parser.Compilable) {
		last := len(s.args) - 1
		s.args[last].T += string(char)
		return s, nil
	},
)
var definedArgType = parser.Make(
	"def_func_arg_type_done",
	parser.Pass[*FunctionDeclaration],
)

var defFuncReady = parser.Make(
	"def_func_prep",
	parser.Pass[*FunctionDeclaration],
)
var defFunction = parser.MakeRecursive(
	"def_func_instruction",
	func(fd *FunctionDeclaration, char byte) (Empty, *FunctionDeclaration) {
		return Empty{}, fd
	},
)

var doneFunction = parser.Make(
	"def_func_done",
	func(r *parser.Recursion, char byte) (Empty, parser.Compilable) {
		fd, _ := r.Obj.(parser.Compilable)
		return Empty{}, fd
	},
)

type DualSubject struct {
	first  string
	second string
}

var secondCall = parser.Make(
	"method_call_or_def_func_start",
	func(s Subject, char byte) (DualSubject, parser.Compilable) {
		return DualSubject{
			first:  s.name,
			second: string(char),
		}, nil
	},
)
var writeSecond = parser.Make(
	"method_call_or_def_func",
	func(s DualSubject, char byte) (DualSubject, parser.Compilable) {
		s.second += string(char)
		return s, nil
	},
)
var defFirstArgType = parser.Make(
	"def_func_first_arg_type",
	func(s DualSubject, char byte) (*FunctionDeclaration, parser.Compilable) {
		return DeclareFunc(s.first,
			ArgDeclaration{
				name: s.second,
				T:    "",
			},
		), nil
	},
)

func writeC(c CCode, char byte) (CCode, parser.Compilable) {
	c += CCode(char)
	return c, nil
}

var cInst = parser.Make(
	"c_declaration",
	writeC,
)

var cReadyClose = parser.Make(
	"c_declaration_maybe_done",
	parser.Pass[CCode],
)

var cAbortClose = parser.Make(
	"c_declaration_resume",
	func(c CCode, char byte) (CCode, parser.Compilable) {
		c += CCode("}" + string(char))
		return c, nil
	},
)

var cAbortReady = parser.Make(
	"c_declaration_may_resume",
	func(c CCode, char byte) (CCode, parser.Compilable) {
		c += CCode('}')
		return c, nil
	},
)

var cDone = parser.Make(
	"c_declared",
	func(c CCode, char byte) (Empty, parser.Compilable) {
		return Empty{}, c
	},
)

func DefValStart(initialize func(char byte) (ValDeclaration, parser.Type)) func(AssignationReciever, byte) (AssignationReciever, parser.Compilable) {
	return func(a AssignationReciever, char byte) (AssignationReciever, parser.Compilable) {
		val, T := initialize(char)
		a.Assign(val)
		a.SetType(T)
		return a, nil
	}
}

var DefValAppend = func(a AssignationReciever, char byte) (AssignationReciever, parser.Compilable) {
	v := a.GetVal()
	v.Add(char)
	a.Assign(v)
	return a, nil
}

var DefinedVarIntStart = parser.Make(
	"define_int_val_start",
	DefValStart(func(char byte) (ValDeclaration, parser.Type) {
		return &rawVal{
			def: string(char),
			T:   Int,
		}, Int
	}),
)
var DefinedVarInt = parser.Make(
	"define_int_val",
	DefValAppend,
)
var DefinedVarStrStart = parser.Make(
	"define_str_val_start",
	DefValStart(func(char byte) (ValDeclaration, parser.Type) {
		return &rawVal{
			def: "",
			T:   RawString,
		}, String
	}),
)
var DefinedVarStr = parser.Make(
	"define_str_val",
	DefValAppend,
)
var DefinedVarReady = parser.Make(
	"defined_str_val_done",
	parser.Pass[AssignationReciever],
)
var DefinedVarDone = parser.Make(
	"def_val_done",
	func(a AssignationReciever, char byte) (Empty, parser.Compilable) {
		return Empty{}, a
	},
)

var instructions = parser.Prep(
	parser.Bind(&ProcedureCall, '-'),
	parser.Bind(&Hashtag, '#'),
	If,
	parser.Bind(&startInstruction, chars.Uncapped...),
)

var lineEnd = []byte{'\n', ';'}
var middleWord = append(chars.Letters, '-', '_')

var subjectAction = parser.Prep(
	parser.Bind(&startDef, ':'),
	parser.Bind(&assignVal, '='),
	parser.Bind(&defProcArgless, '{'),
)
var subjectDef = parser.Prep(append(
	subjectAction,
	parser.Bind(&subject, middleWord...),
	parser.Bind(&subjectDone, ' '),
)...)
var assign = parser.Prep(
	parser.Bind(&DefinedVarIntStart, chars.Nums...),
	parser.Bind(&DefinedVarStrStart, '"'),
)

func Init() {
	Root.Has(parser.Ignoring(' ').Has(append(
		instructions,
		parser.Bind(&Root, lineEnd...),
	)...)...)
	initInstructions()
}
func initInstructions() {
	initIf()
	funcCall()
	subjects()
	vars()
	vals()
	funcs()
	Hashtag.Has(
		parser.Bind(&cReadyStart, 'C'),
		parser.Bind(&comment, ' '),
	)
	comment.Has(
		parser.Bind[Empty](nil, '\n'),
		parser.Bind(&comment, chars.All...),
	)
	C()
}
func initIf() {
	If.HasAbort(
		subjectDef...,
	)
	If.HasAfter(
		parser.Bind(&IfCondition, ' '),
		parser.Bind(&IfAbort, middleWord...),
	)
	IfAbort.Has(
		subjectDef...,
	)
	IfCondition.HasInside(parser.Ignoring(' ', '\n').Has(
		assign...,
	)...)
	IfCondition.HasAfter(
		parser.Bind(&IfReady, '{'),
	)
	IfReady.Has(
		parser.Bind(&IfInstructions, chars.All...),
	)
	IfInstructions.HasInside(parser.Ignoring(' ', '\n').Has(
		instructions...,
	)...)
	IfInstructions.HasAfter(
		parser.Bind(&IfDone, '}'),
	)
}
func funcCall() {
	ProcedureCall.Has(parser.Ignoring(' ').Has(
		parser.Bind(&startCallFunc, chars.Uncapped...),
	)...)
	startCallFunc.Has(
		parser.Bind(&callFunc, middleWord...),
	)
	callFunc.Has(
		parser.Bind(&endCall, lineEnd...),
		parser.Bind(&readyCallArg, ' '),
		parser.Bind(&callFunc, middleWord...),
	)
	newArg := parser.Prep(
		parser.Bind(&addStrArg, '"'),
		parser.Bind(&addVarArg, chars.Uncapped...),
	)
	readyCallArg.Has(parser.Ignoring(' ').Has(
		append([]parser.Linkable[ProcCall]{parser.Bind(&endCall, lineEnd...)},
			newArg...)...,
	)...)
	argCall := parser.Prep(
		parser.Bind(&writeArg, middleWord...),
		parser.Bind(&wantCallArg, ','),
		parser.Bind(&endCall, lineEnd...),
	)
	addVarArg.Has(
		argCall...,
	)
	writeArg.Has(
		argCall...,
	)
	argStr := parser.Prep(
		parser.Bind(&endStrArg, '"'),
		parser.Bind(&writeStrArg, chars.All...),
	)
	addStrArg.Has(
		argStr...,
	)
	writeStrArg.Has(
		argStr...,
	)
	endStrArg.Has(
		parser.Bind(&wantCallArg, ','),
		parser.Bind(&endCall, lineEnd...),
	)
	wantCallArg.Has(parser.Ignoring(' ', '\n').Has(
		newArg...,
	)...)
	endCall.Has(
		parser.Bind[Empty](nil, chars.All...),
	)
}
func subjects() {
	startInstruction.Has(
		subjectDef...,
	)
	subject.Has(
		subjectDef...,
	)
	subjectDone.Has(
		parser.Ignoring(' ').Has(append(
			subjectAction,
			parser.Bind(&secondCall, chars.Uncapped...),
		)...)...,
	)
	var secondSubject = parser.Prep(
		parser.Bind(&defProcSecondArg, ','),
		parser.Bind(&defProcSingleArg, '{'),
		parser.Bind(&defFirstArgType, ' '),
		parser.Bind(&writeSecond, middleWord...),
	)
	secondCall.Has(
		secondSubject...,
	)
	writeSecond.Has(
		secondSubject...,
	)
}
func vars() {
	startDef.Has(
		parser.Ignoring(' ').Has(
			parser.Bind(&startDefinedVar, '='),
		)...,
	)
	startDefinedVar.Has(
		parser.Ignoring(' ').Has(
			assign...,
		)...,
	)
	assignVal.Has(
		parser.Ignoring(' ').Has(
			assign...,
		)...,
	)

}
func vals() {
	val(&DefinedVarIntStart, &DefinedVarInt,
		parser.Bind(&DefinedVarInt, chars.Nums...),
		parser.Bind(&DefinedVarDone, lineEnd...),
	)
	val(&DefinedVarStrStart, &DefinedVarStr,
		parser.Bind(&DefinedVarReady, '"'),
		parser.Bind(&DefinedVarStr, chars.All...),
	)
	DefinedVarReady.Has(parser.Ignoring(' ').Has(
		parser.Bind(&DefinedVarDone, lineEnd...),
	)...)
	DefinedVarDone.Has(
		parser.Bind[Empty](nil, chars.All...),
	)
}
func funcs() {
	readyInst := parser.Ignoring('\n', ' ').Has(
		parser.Bind(&defFunction, chars.All...),
	)
	defProcArgless.Has(
		readyInst...,
	)
	defProcSingleArg.Has(
		readyInst...,
	)
	readyType := parser.Ignoring(' ').Has(
		parser.Bind(&defAddArg, ','),
		parser.Bind(&defFuncReady, '{'),
		parser.Bind(&defArgType, chars.Capitalized...),
	)
	defFirstArgType.Has(readyType...)
	var readyArg = parser.Ignoring(' ').Has(
		parser.Bind(&defArg, middleWord...),
	)
	defProcSecondArg.Has(
		readyArg...,
	)
	defAddArg.Has(
		readyArg...,
	)
	defArg.Has(append(
		[]parser.Linkable[*FunctionDeclaration]{parser.Bind(&defArg, middleWord...)},
		parser.Bind(&defAddArg, ','),
		parser.Bind(&defArgReadyType, ' '),
	)...)
	defArgReadyType.Has(
		readyType...,
	)
	argDone := parser.Prep(
		parser.Bind(&defAddArg, ','),
		parser.Bind(&defFuncReady, '{'),
	)
	defArgType.Has(append(
		argDone,
		parser.Bind(&defArgType, middleWord...),
		parser.Bind(&definedArgType, ' '),
	)...)
	definedArgType.Has(parser.Ignoring(' ').Has(
		argDone...,
	)...)
	defFuncReady.Has(
		readyInst...,
	)
	defFunction.HasInside(parser.Ignoring('\n', ' ').Has(
		instructions...,
	)...)
	defFunction.HasAfter(
		parser.Bind(&doneFunction, '}'),
	)
	doneFunction.Has(
		parser.Bind[Empty](nil, chars.All...),
	)
}
func val(start *parser.Node[AssignationReciever, AssignationReciever], assign *parser.Node[AssignationReciever, AssignationReciever], links ...parser.Linkable[AssignationReciever]) {
	start.Has(
		links...,
	)
	assign.Has(
		links...,
	)
}
func C() {
	cReadyStart.Has(parser.Ignoring('\n', ' ').Has(
		parser.Bind(&cStart, '{'),
	)...)
	var writeC = parser.Prep(
		parser.Bind(&cReadyClose, '}'),
		parser.Bind(&cInst, chars.All...),
	)
	cStart.Has(
		writeC...,
	)
	cInst.Has(
		writeC...,
	)
	cAbortClose.Has(
		writeC...,
	)
	var readyClose = parser.Prep(
		parser.Bind(&cDone, 'C'),
		parser.Bind(&cAbortReady, '}'),
		parser.Bind(&cAbortClose, chars.All...),
	)
	cReadyClose.Has(
		readyClose...,
	)
	cAbortReady.Has(
		readyClose...,
	)
	cDone.Has(
		parser.Bind[Empty](nil, chars.All...),
	)
}
