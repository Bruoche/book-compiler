package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/Bruoche/book-compiler/internal/our"
	"github.com/Bruoche/book-compiler/pkg/parser"
)

func main() {
	flag.Parse()
	args := flag.Args()
	action, err := GetAction(args)
	handle(err)
	handle(action(args[1:]...))
}

type Action func(args ...string) error

var commands = map[string]Action{
	"build": Compile,
	"run":   Run,
	"fsa":   Show,
}

func Show(args ...string) error {
	if len(args) <= 0 {
		return fmt.Errorf("Please specify a file to output the automata description to. No args given for output path.")
	}
	f, err := os.Create(args[0])
	if err != nil {
		return err
	}
	defer func() {
		err = f.Close()
	}()
	w := bufio.NewWriter(f)
	w.WriteString("digraph Book {\n")
	our.Init()
	queue := []parser.Processor{&our.Root}
	handled := []string{"ignored"}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, node := range current.Links() {
			out := fmt.Sprintf("    \"%s\" -> \"%s\" [label=%s]\n",
				current.GetName(),
				node.Target().GetName(),
				strconv.Quote(parser.Format(node.Chars())),
			)
			if !strings.Contains(out, "ignored") {
				w.WriteString(out)
			}
			if !slices.Contains(handled, node.Target().GetName()) {
				queue = append(queue, node.Target())
				handled = append(handled, node.Target().GetName())
			}
		}
	}
	w.WriteString("}")
	w.Flush()
	return nil
}

func GetAction(args []string) (Action, error) {
	keys := []string{}
	for command := range commands {
		keys = append(keys, string(command))
	}
	expectedActionsLabel := strings.Join(keys, "\", \"")
	if len(args) <= 0 {
		return nil, fmt.Errorf("No action given, please use arguments \"%s\"", expectedActionsLabel)
	}
	action, ok := commands[args[0]]
	if !ok {
		return nil, fmt.Errorf("The action \"%s\" isn't recognised. Expected \"%s\"", args[0], expectedActionsLabel)
	}
	return action, nil
}

func Compile(args ...string) error {
	if len(args) <= 0 {
		return fmt.Errorf("No path given, please specify a path to the sources compile.")
	}
	_, err := getSources(args[0])
	return err
}

func getSources(name string) (string, error) {
	fmt.Println("Compiling...")
	our.Init()
	return compile(name)
}

func Run(args ...string) error {
	if len(args) <= 0 {
		return fmt.Errorf("No path given, please specify a path to the sources compile.")
	}
	sources, err := getSources(args[0])
	if err != nil {
		return err
	}
	return run(sources, args[0])
}

func handle(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run(path, output string) error {
	build := exec.Command("wsl", "gcc", path, "-o", output)
	out, err := build.CombinedOutput()
	fmt.Println(string(out))
	if err != nil {
		return fmt.Errorf("C Compilation error: %s", err)
	}
	run := exec.Command("wsl", "./"+output)
	out, err = run.CombinedOutput()
	fmt.Println(string(out))
	if err != nil {
		return fmt.Errorf("Runtime error: %s", err)
	}
	return nil
}

func compile(filename string) (string, error) {
	c, err := Read(filename)
	if err != nil {
		return "", fmt.Errorf("Syntax error: %s\n", err)
	}
	result, err := Write(c, filename)
	if err != nil {
		return "", fmt.Errorf("Compilation error: %s\n", err)
	}
	return result, nil
}

func Read(filename string) (parser.IR, error) {
	path := fmt.Sprintf("./%s.bk", filename)
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	c, err := process(path, r, &our.Root)
	if err != nil {
		return c, err
	}
	return c, nil
}

func Write(c parser.IR, filename string) (string, error) {
	path := fmt.Sprintf("./%s.c", filename)
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer func() {
		err = f.Close()
	}()
	w := bufio.NewWriter(f)
	err = c.Compile(w)
	if err != nil {
		return "", err
	}
	err = w.Flush()
	return path, err
}

func process(path string, r *bufio.Reader, root parser.Processor) (parser.IR, error) {
	var ignored = parser.Lookup{}
	ignored['\r'] = true
	var c parser.IR = our.IR()
	var node parser.Processor = root
	var object any = our.Empty{}
	tracker := PositionalTracker{
		path: path,
		line: 0,
		char: 0,
	}
	char := byte(0)
	for true {
		var err error
		if !ignored[char] {
			defined, err := node.Try(object, char)
			if err != nil {
				return c, tracker.Throw(err)
			}
			if defined != nil {
				c.Add(parser.Blame(tracker.path, tracker.line, defined))
			}
			object = node.Get()
		}
		char, err = r.ReadByte()
		if err != nil {
			if err == io.EOF {
				last, done := object.(parser.Compilable)
				if done {
					c.Add(parser.Blame(tracker.path, tracker.line, last))
					return c, nil
				}
				_, done = object.(our.Empty)
				if done {
					return c, nil
				}
				return c, fmt.Errorf("%s: Unepected end of file, last statement %v is uncompilable.", err, object)
			}
			return c, tracker.Throw(err)
		}
		tracker.Increment(char)
		if !ignored[char] {
			node, err = node.Next(char)
			if err != nil {
				return c, tracker.Throw(err)
			}
			if node == nil {
				node, err = root.Next(char)
				if err != nil {
					return c, err
				}
			}
		}
	}
	return c, nil
}

type CompilationError string

var _ error = CompilationError("")

func (err CompilationError) Error() string {
	return string(err)
}

type PositionalTracker struct {
	path string
	line int
	char int
}

func (t PositionalTracker) Throw(err error) CompilationError {
	return CompilationError(fmt.Sprintf("%s:%d:%d: %s", t.path, t.line+1, t.char+1, err))
}

func (t *PositionalTracker) Increment(char byte) {
	if char == '\n' {
		t.char = 0
		t.line += 1
	} else {
		t.char += 1
	}
}
