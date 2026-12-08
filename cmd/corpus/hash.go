package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/pbleisch/corpus/bind"
)

// hashCmd prints one entry's norm:1 binding hash, the digest a tool that
// records approvals keys them to. An entry with nothing to bind is refused,
// with the reason, and exits 1: it has no hash, which is an answer.
func hashCmd(args []string, stdout, stderr io.Writer) int {
	fs, root := flags("hash", stderr)
	rest, err := parse(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(rest) != 1 {
		fmt.Fprint(stderr, "corpus: hash takes one entry, as type:slug or a slug only one type has\n")
		return exitUsage
	}

	c, code := open(*root, stderr)
	if code != exitOK {
		return code
	}
	e, err := c.Lookup(rest[0])
	if err != nil {
		fmt.Fprintf(stderr, "corpus: %s\n", err)
		return exitUsage
	}
	sc, _ := c.Schemas.For(e.Artifact.Kind)
	h, err := bind.Entry(e, sc)
	var refused *bind.Unbindable
	switch {
	case errors.As(err, &refused):
		fmt.Fprintf(stderr, "corpus: %s (%s)\n", refused, refused.Reason)
		return exitFound
	case err != nil:
		fmt.Fprintf(stderr, "corpus: %s\n", err)
		return exitUsage
	}
	fmt.Fprintln(stdout, h)
	return exitOK
}
