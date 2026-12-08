// Command corpus checks, lists, exports and hashes a corpus, and scaffolds new
// entries. docs/spec.md is the format it reads; README.md has its usage.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	corpus "github.com/pbleisch/corpus"
)

// Exit codes. Every verb uses the same three.
const (
	exitOK = 0
	// exitFound is a finding: problems in the corpus, or an entry with no
	// binding hash.
	exitFound = 1
	// exitUsage is a command that could not be carried out: a bad argument, or
	// a corpus that could not be read.
	exitUsage = 2
)

// version is set at build time with -ldflags "-X main.version=v0.1.0". When
// it is not, the module version go install recorded is used.
var version = ""

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type verb struct {
	name    string
	summary string
	run     func(args []string, stdout, stderr io.Writer) int
}

// verbs are listed in the order help prints them.
var verbs []verb

func init() {
	verbs = []verb{
		{"check", "report everything wrong with the corpus; exit 1 if anything is", checkCmd},
		{"list", "list the entries", listCmd},
		{"new", "write a new entry of a type, shaped by its schema", newCmd},
		{"export", "write every entry, parsed, as JSON", exportCmd},
		{"hash", "print an entry's norm:1 binding hash", hashCmd},
		{"version", "print the version", versionCmd},
		{"help", "print this help", helpCmd},
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return exitUsage
	}
	name := args[0]
	switch name {
	case "-h", "-help", "--help":
		name = "help"
	case "-version", "--version":
		name = "version"
	}
	for _, v := range verbs {
		if v.name == name {
			return v.run(args[1:], stdout, stderr)
		}
	}
	fmt.Fprintf(stderr, "corpus: no verb %q\n\n", name)
	usage(stderr)
	return exitUsage
}

func usage(w io.Writer) {
	fmt.Fprint(w, "usage: corpus <verb> [flags] [arguments]\n\n")
	for _, v := range verbs {
		fmt.Fprintf(w, "  %-8s %s\n", v.name, v.summary)
	}
	fmt.Fprint(w, "\nEvery verb but version and help reads the corpus at --corpus DIR, or by\n"+
		"default the docs/ directory of the git repository it is run in.\n"+
		"Run corpus <verb> -h for a verb's flags.\n")
}

func helpCmd(args []string, stdout, stderr io.Writer) int {
	usage(stdout)
	return exitOK
}

func versionCmd(args []string, stdout, stderr io.Writer) int {
	fmt.Fprintf(stdout, "corpus %s\n", currentVersion())
	return exitOK
}

func currentVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

// flags starts a verb's flag set with the one flag every reading verb takes.
func flags(name string, stderr io.Writer) (*flag.FlagSet, *string) {
	fs := flag.NewFlagSet("corpus "+name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("corpus", "", "the corpus root; by default docs/ in the enclosing git repository")
	return fs, root
}

// parse reads flags wherever they are among the arguments, so that
// `corpus new decision a-slug --set k=v` works as well as flags first.
// Everything after a bare -- is an argument.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var rest []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		remaining := fs.Args()
		if consumed := len(args) - len(remaining); consumed > 0 && args[consumed-1] == "--" {
			return append(rest, remaining...), nil
		}
		if len(remaining) == 0 {
			break
		}
		rest = append(rest, remaining[0])
		args = remaining[1:]
	}
	return rest, nil
}

// open loads the corpus a verb was pointed at. A corpus that cannot be read
// is exitUsage: the question was not answered, which is not the same as an
// answer with problems in it.
func open(root string, stderr io.Writer) (*corpus.Corpus, int) {
	var workspace string
	var err error
	if root == "" {
		wd, werr := os.Getwd()
		if werr != nil {
			fmt.Fprintf(stderr, "corpus: %s\n", werr)
			return nil, exitUsage
		}
		root, workspace, err = corpus.FindRoot(wd)
		if errors.Is(err, corpus.ErrNoRepository) {
			fmt.Fprintf(stderr, "corpus: %s; pass --corpus DIR\n", err)
			return nil, exitUsage
		}
	} else {
		workspace, err = corpus.Workspace(root)
	}
	if err != nil {
		fmt.Fprintf(stderr, "corpus: %s\n", err)
		return nil, exitUsage
	}
	c, err := corpus.Load(root, workspace)
	if err != nil {
		fmt.Fprintf(stderr, "corpus: %s\n", firstLine(err.Error()))
		return nil, exitUsage
	}
	return c, exitOK
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	if strings.HasSuffix(noun, "y") {
		return fmt.Sprintf("%d %sies", n, strings.TrimSuffix(noun, "y"))
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
