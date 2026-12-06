package parser

import (
	"bufio"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/Bruoche/book-compiler/pkg/chars"
)

type IR interface {
	Add(object Blamable)
	Compile(*bufio.Writer) error
	Parsed() []Blamable
}

type Blamable struct {
	obj      Compilable
	filename string
	line     int
}

func Blame(filename string, line int, obj Compilable) Blamable {
	return Blamable{
		obj:      obj,
		filename: filename,
		line:     line,
	}
}
func (b Blamable) Get() Compilable {
	return b.obj
}
func (b Blamable) Blame() (filename string, line int) {
	return b.filename, b.line
}

type Compilable interface {
	Declare(*Stack) (declared []string, assign []string, err error)
}

type Stack []State

func (s Stack) GetTypes() []Type {
	types := []Type{}
	for _, state := range s {
		types = append(types, state.GetTypes()...)
	}
	return types
}
func (s Stack) GetVars() []Var {
	vars := []Var{}
	for _, state := range s {
		vars = append(vars, state.GetVars()...)
	}
	return vars
}
func (s Stack) GetFuncs() []Func {
	funcs := []Func{}
	for _, state := range s {
		funcs = append(funcs, state.GetFuncs()...)
	}
	return funcs
}
func (s Stack) AddVar(v Var) error {
	for _, state := range s {
		err := state.VetVar(v)
		if err != nil {
			return err
		}
	}
	if !s.hasType(v.Type()) {
		return fmt.Errorf("Unknown type %s assigned to variable %s.", v.Type().GetName(), v.GetName())
	}
	s.top().NewVar(v)
	return nil
}
func (s Stack) AddType(T Type) error {
	for _, state := range s {
		err := state.VetType(T)
		if err != nil {
			return err
		}
	}
	s.top().NewType(T)
	return nil
}
func (s Stack) AddFunc(f Func) error {
	for _, state := range s {
		err := state.VetFunc(f)
		if err != nil {
			return err
		}
		for _, arg := range f.Args() {
			err := state.VetVar(arg)
			if err != nil {
				return fmt.Errorf("Error creating argument for function \"%s\": %s", f.GetName(), err)
			}
		}
	}
	if f.Return() != nil && !s.hasType(f.Return()) {
		return fmt.Errorf("Unknown type \"%s\" returned by the function %s", f.Return().GetName(), f.GetName())
	}
	for _, arg := range f.Args() {
		if !s.hasType(arg.Type()) {
			return fmt.Errorf("Error creating argument for function \"%s\": The type %s used for variable %s is undefined", f.GetName(), arg.Type().GetName(), arg.GetName())
		}
	}
	s.top().NewFunc(f)
	return nil
}
func (s Stack) hasType(T Type) bool {
	for _, state := range s {
		for _, defined := range state.GetTypes() {
			if T != nil && defined.GetName() == T.GetName() {
				return true
			}
		}
	}
	return false
}
func (s Stack) Pop() (free []string, err error) {
	i := 0
	for i < len(s.top().GetVars()) {
		v := s.top().GetVars()[i]
		if v.Allocated() {
			free = append(free, Line("free(%s)", v.Signature()))
			err := s.top().Remove(v)
			if err != nil {
				return free, err
			}
		} else {
			i++
		}
	}
	return free, nil
}
func (s Stack) top() State {
	if len(s) <= 0 {
		return nil
	}
	return s[len(s)-1]
}

type State interface {
	GetTypes() []Type
	GetVars() []Var
	GetFuncs() []Func
	NewType(Type)
	NewVar(Var)
	NewFunc(Func)
	VetType(Type) error
	VetVar(Signature) error
	VetFunc(Func) error
	Remove(Signature) error
}

func Compile(instructions []Blamable, stack *Stack) (globals []string, main []string, err error) {
	for _, inst := range instructions {
		filename, line := inst.Blame()
		declared, assign, err := inst.Get().Declare(stack)
		if err != nil {
			return globals, main, fmt.Errorf("%s:%d: %s", filename, line, err)
		}
		globals = appendBlamed(globals, declared, filename, line)
		main = appendBlamed(main, assign, filename, line)
	}
	freed, err := stack.Pop()
	main = append(main, freed...)
	return globals, main, err
}

func appendBlamed(oldLines []string, newLines []string, filename string, index int) []string {
	for _, new := range newLines {
		comment := "\n"
		if filename != "" {
			comment = fmt.Sprintf(" // %s:%d\n", filename, index)
		}
		oldLines = append(oldLines, strings.ReplaceAll(new, "\n", comment))
	}
	return oldLines
}

func Line(format string, vals ...any) string {
	return fmt.Sprintf(format+";\n", vals...)
}

type Type interface {
	Translatable
	DefineVar(name string, val string) (declare []string, assign []string, result []Var, err error)
	CompileVal(val string) (string, error)
	Assign(*Stack, string, Val) ([]string, error)
	Recieve(Val) (string, error)
}

type Var interface {
	Signature
	Allocated() bool
}

type Val interface {
	Signature() (string, error)
	Type() Type
}

type Signature interface {
	Translatable
	Type() Type
}

type Func interface {
	Translatable
	Return() Type
	Args() []Signature
}

type Translatable interface {
	Namable
	Signature() string
}

type Namable interface {
	GetName() string
}

type Lookup [256]bool

type AutomataLink struct {
	target Processor
	chars  []string
}

func (a AutomataLink) Target() Processor {
	return a.target
}
func (a AutomataLink) Chars() []string {
	return a.chars
}

type Processor interface {
	Namable
	Try(any, byte) (defined Compilable, err error)
	Get() any
	Next(byte) (Processor, error)
	Links() []AutomataLink
}

type Node[I, O any] struct {
	name    string
	links   []Linkable[O]
	process func(I, byte) (O, Compilable)
	result  O
}

var _ Processor = &Node[any, any]{}

func Make[I, O any](name string, process func(I, byte) (O, Compilable)) Node[I, O] {
	var new O
	return Node[I, O]{
		name:    name,
		links:   []Linkable[O]{}, // Links given after to avoid circular assignation
		process: process,
		result:  new,
	}
}
func (n Node[I, O]) GetName() string {
	return n.name
}
func (n *Node[I, O]) Has(nodes ...Linkable[O]) {
	if len(nodes) <= 0 {
		fmt.Printf("Warning: Node %s has no links defined.\n", n.name)
	}
	n.links = nodes
}
func (n *Node[I, O]) Process(in I, char byte) Compilable {
	result, returned := n.process(in, char)
	n.result = result
	return returned
}
func (n *Node[I, O]) Try(in any, char byte) (Compilable, error) {
	valid, ok := in.(I)
	if !ok {
		return nil, fmt.Errorf("Compiler error: got type %T inside %s instead of expected type %T", in, n.name, valid)
	}
	defined := n.Process(valid, char)
	return defined, nil
}
func (n Node[I, O]) Get() any {
	return n.result
}
func (n Node[I, O]) Next(char byte) (next Processor, err error) {
	return nextIn(char, n.name, n.links)
}
func (n Node[I, O]) Links() []AutomataLink {
	processors := []AutomataLink{}
	for _, link := range n.links {
		processors = append(processors, AutomataLink{
			target: link,
			chars:  link.Handled(),
		})
	}
	return processors
}

type KeywordNode[I, IR, O any] struct {
	name       string
	keyword    string
	index      int
	ongoing    I
	abort      func(string, int, I) IR
	abortLinks []Linkable[IR]
	finialize  func(I) (O, Compilable)
	result     O
	afterLinks []Linkable[O]
}

var _ Processor = &KeywordNode[any, any, any]{}
var _ Linkable[any] = &KeywordNode[any, any, any]{}

func Keyword[I, IR, O any](
	name string,
	keyword string,
	abort func(string, int, I) IR,
	process func(I) (O, Compilable),
) *KeywordNode[I, IR, O] {
	return &KeywordNode[I, IR, O]{
		name:       name,
		keyword:    keyword,
		finialize:  process,
		index:      0,
		abort:      abort,
		abortLinks: []Linkable[IR]{},
		afterLinks: []Linkable[O]{},
	}
}

func (n KeywordNode[I, IR, O]) GetName() string {
	return n.name
}
func (n KeywordNode[I, IR, O]) Keyword() string {
	return n.keyword
}
func (n *KeywordNode[I, IR, O]) HasAbort(links ...Linkable[IR]) {
	n.abortLinks = links
}
func (n *KeywordNode[I, IR, O]) HasAfter(links ...Linkable[O]) {
	n.afterLinks = links
}
func (n *KeywordNode[I, IR, O]) Try(in any, char byte) (defined Compilable, err error) {
	v, ok := in.(I)
	if !ok {
		return nil, fmt.Errorf("%s: Unexpected type %T recieved: expected %T", n.name, in, v)
	}
	if char != n.keyword[n.index] {
		return nil, fmt.Errorf("%s: Unexpected char recieved: expected %s", n.name, string(n.keyword[n.index]))
	}
	n.index++
	if n.index == len(n.keyword) {
		result, compilable := n.finialize(v)
		n.result = result
		return compilable, nil
	}
	n.ongoing = v
	return nil, nil
}
func (n KeywordNode[I, IR, O]) Process(in I, char byte) Compilable {
	_, result := n.finialize(in)
	return result
}
func (n KeywordNode[I, IR, O]) Get() any {
	if n.index == len(n.keyword) {
		return n.result
	}
	return n.ongoing
}
func (n *KeywordNode[I, IR, O]) Next(char byte) (Processor, error) {
	if n.index >= len(n.keyword) {
		fmt.Println("Finalized, trying after links")
		return nextIn(char, n.name, n.afterLinks)
	}
	if n.keyword[n.index] == char {
		fmt.Println("Still ok, returning self")
		return n, nil
	}
	n.index = 0
	fmt.Printf("Got unexpected '%s' instead of '%s'\n", string(char), string(n.keyword[n.index]))
	return nextIn(char, n.name, n.abortLinks)
}
func (n *KeywordNode[I, IR, O]) Links() []AutomataLink {
	links := []AutomataLink{{
		target: n,
		chars:  []string{string(n.keyword[n.index])},
	}}
	for _, link := range n.abortLinks {
		links = append(links, AutomataLink{
			target: link,
			chars:  link.Handled(),
		})
	}
	for _, link := range n.afterLinks {
		links = append(links, AutomataLink{
			target: link,
			chars:  link.Handled(),
		})
	}
	return links
}
func (n KeywordNode[I, IR, O]) CanHandle(char byte) bool {
	return char == n.keyword[0]
}
func (n KeywordNode[I, IR, O]) Handled() []string {
	return []string{n.keyword}
}
func (n KeywordNode[I, IR, O]) isEnd() bool {
	return false
}

func nextIn[I any](char byte, source string, candidates []Linkable[I]) (Processor, error) {
	handled := []string{}
	for _, linkable := range candidates {
		if linkable.CanHandle(char) {
			if linkable.isEnd() {
				return nil, nil
			}
			return linkable, nil
		}
		handled = append(handled, describe(linkable))
	}
	return nil, fmt.Errorf("%s", strings.ReplaceAll(fmt.Sprintf(
		"%s: Unhandled char '%s', expected: %s",
		source, string(char), strings.Join(handled, " or "),
	), "\n", "\\n"))
}

type Recursion struct {
	Obj    any
	target Processor
}

type CompilableState[T any] interface {
	Compilable
	Add(T)
}

type StateNode[I, IR any, OT any, O CompilableState[OT]] struct {
	name       string
	init       func(I, byte) (IR, O)
	root       []Linkable[IR]
	ongoing    *Recursion
	latest     Processor
	result     CompilableState[OT]
	readyDone  bool
	linksAfter []Linkable[*Recursion]
}

var _ Processor = &StateNode[any, any, Compilable, CompilableState[Compilable]]{}
var _ Nodable[any] = &StateNode[any, any, Compilable, CompilableState[Compilable]]{}

func MakeRecursive[I, IR any, OT any, O CompilableState[OT]](
	name string,
	init func(I, byte) (IR, O),
) StateNode[I, IR, OT, O] {
	return StateNode[I, IR, OT, O]{
		name:       name,
		init:       init,
		root:       []Linkable[IR]{},
		linksAfter: []Linkable[*Recursion]{},
	}
}

func (n StateNode[I, IR, OT, O]) GetName() string {
	return n.name
}
func (n *StateNode[I, IR, OT, O]) Try(in any, char byte) (defined Compilable, err error) {
	obj := in
	var processor Processor
	switch v := in.(type) {
	case I: // First run
		ir, o := n.init(v, char)
		obj = ir
		n.result = o
		processor, err = nextIn(char, n.name, n.root)
		if err != nil {
			return nil, err
		}
	case *Recursion: // After
		obj = v.Obj
		processor = v.target
		if processor == nil {
			latest := v.Obj
			ir, ok := latest.(IR)
			if !ok {
				return nil, fmt.Errorf("%s: Unhandled object %T recieved, expected %v", n.name, latest, reflect.TypeFor[IR]())
			}
			obj = ir
			processor, err = nextIn(char, n.name, n.root)
			if err != nil {
				return nil, err
			}
		}
	default:
		return nil, fmt.Errorf("%s: Unhandled object %T recieved.", n.name, in)
	}
	compilable, err := processor.Try(obj, char)
	if err != nil {
		return nil, err
	}
	if compilable != nil {
		n.readyDone = true
		compilableResult, ok := compilable.(OT)
		if !ok {
			return nil, fmt.Errorf("Invalid compilable object %T obtained, expected %v", compilable, reflect.TypeFor[OT]())
		}
		n.result.Add(compilableResult)
	} else {
		n.readyDone = false
	}
	n.ongoing = &Recursion{
		Obj:    processor.Get(),
		target: nil,
	}
	n.latest = processor
	return nil, nil
}
func (n StateNode[I, IR, OT, O]) Process(in I, char byte) Compilable {
	return nil // Just defined to specify the type of I
}
func (n StateNode[I, IR, OT, O]) Get() any {
	return n.ongoing
}
func (n *StateNode[I, IR, OT, O]) Next(char byte) (Processor, error) {
	next, err := n.innerNext(char)
	n.ongoing.target = next
	if err != nil {
		v, ok := n.ongoing.Obj.(OT)
		if ok {
			n.result.Add(v)
			n.ongoing.Obj = n.result
			return nextIn(char, n.name, n.linksAfter)
		} else {
			return next, err
		}
	}
	if next == nil {
		next, err := nextIn(char, n.name, n.linksAfter)
		if err == nil {
			n.ongoing.Obj = n.result
			return next, nil
		}
	}
	return n, err
}
func (n StateNode[I, IR, OT, O]) innerNext(char byte) (Processor, error) {
	var err error
	next, nerr := n.latest.Next(char)
	if nerr != nil {
		err = fmt.Errorf("Couldn't find a candidate in %s: %s", n.name, errors.Join(err, nerr))
	}
	return next, err
}
func (n *StateNode[I, IR, OT, O]) HasInside(links ...Linkable[IR]) {
	n.root = links
}
func (n *StateNode[I, IR, OT, O]) HasAfter(links ...Linkable[*Recursion]) {
	n.linksAfter = links
}
func (n *StateNode[I, IR, OT, O]) Links() []AutomataLink {
	processors := []AutomataLink{}
	for _, link := range n.root {
		processors = append(processors, AutomataLink{
			target: link,
			chars:  link.Handled(),
		})
	}
	for _, link := range n.linksAfter {
		processors = append(processors, AutomataLink{
			target: link,
			chars:  link.Handled(),
		})
	}
	return processors
}

func describe[T any](l Linkable[T]) string {
	return fmt.Sprintf("%s (%s)", l.GetName(), Format(l.Handled()))
}

func Format(linkChars []string) string {
	if len(linkChars) == len(chars.All) {
		return "(any)"
	}
	allowed := make([]string, 0)
	streak := make([]byte, 0)
	for _, handled := range linkChars {
		streak, allowed = streak_or_merge(streak, allowed, handled[0])
	}
	allowed = merge_formatted(streak, allowed)
	return strings.Join(allowed, "|")
}

func streak_or_merge(streak []byte, allowed []string, char byte) ([]byte, []string) {
	if len(streak) <= 0 {
		return append(streak, char), allowed
	}
	last := streak[len(streak)-1]
	if char == last+1 {
		return append(streak, char), allowed
	} else {
		return []byte{char}, merge_formatted(streak, allowed)
	}
}

func merge_formatted(streak []byte, allowed []string) []string {
	if len(streak) <= 0 {
		return allowed
	}
	if len(streak) <= 1 {
		return append(allowed, fmt.Sprintf("'%s'", string(streak[0])))
	}
	return append(allowed, fmt.Sprintf("[%s-%s]", string(streak[0]), string(streak[len(streak)-1])))
}

type Nodable[I any] interface {
	Processor
	GetName() string
	Process(in I, char byte) Compilable
}

type Linkable[I any] interface {
	Nodable[I]
	CanHandle(byte) bool
	Handled() []string
	isEnd() bool
}

func Bind[I any](n Nodable[I], chars ...byte) Linkable[I] {
	var handled Lookup
	for _, char := range chars {
		handled[char] = true
	}
	return &Link[I]{
		n,
		handled,
	}
}

type ignorer []byte

func Ignoring(chars ...byte) ignorer {
	return ignorer(chars)
}

func (ignored ignorer) Has[IO any](links ...Linkable[IO]) []Linkable[IO] {
	node := Make(
		"ignored",
		Pass[IO],
	)
	bind := append(links, Bind(&node, []byte(ignored)...))
	node.Has(bind...)
	return Prep(bind...)
}

func Prep[I any](links ...Linkable[I]) []Linkable[I] {
	return links
}

type Link[I any] struct {
	Nodable[I]
	handled Lookup
}

var _ Linkable[any] = &Link[any]{}

func (l Link[I]) CanHandle(char byte) bool {
	return l.handled[char]
}
func (l Link[I]) Handled() []string {
	handled := []string{}
	for i, canHandle := range l.handled {
		if canHandle {
			handled = append(handled, string(byte(i)))
		}
	}
	return handled
}
func (l Link[I]) isEnd() bool {
	return l.Nodable == nil
}

func Pass[IO any](io IO, _ byte) (IO, Compilable) {
	return io, nil
}
