// Package flagfile reads command line flags from files.
//
// To use it, define your flagfile flag
//
//	flagfile = flag.String("flagfile", "/etc/foo.conf", "Path of configuration file")
//
// Then parse the flags and then the contents of the flagfile:
//
//	flag.Parse()
//	flagfile.Parse(*flagfile)
package flagfile

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

func Parse(path string) error {
	return ParseFlagSet(flag.CommandLine, path)
}

func ParseFlagSet(fs *flag.FlagSet, path string) error {
	err := parseFlagSet(fs, path)

	if err != nil {
		switch fs.ErrorHandling() {
		case flag.ContinueOnError:
			return err
		case flag.ExitOnError:
			fmt.Fprintln(os.Stderr, err)
			fmt.Fprintln(os.Stderr)
			fs.Usage()
			os.Exit(2)
		case flag.PanicOnError:
			fmt.Fprintln(os.Stderr, err)
			fmt.Fprintln(os.Stderr)
			fs.Usage()
			panic(err)
		}
	}
	return nil
}

func parseFlagSet(fs *flag.FlagSet, path string) error {
	r, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// We ignore it if the file is missing
			return nil
		}
		return fmt.Errorf("opening flagfile: %v", err)
	}
	defer r.Close()

	s := bufio.NewScanner(r)
	for s.Scan() {
		line := strings.TrimSuffix(s.Text(), "\n")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		def, ok := strings.CutPrefix(line, "--")
		if !ok {
			def, ok = strings.CutPrefix(line, "-")
		}
		if !ok {
			return fmt.Errorf("line should start with '--' or '-': %q", line)
		}

		k, v, ok := strings.Cut(def, "=")
		if !ok {
			return fmt.Errorf("flag definition is missing the '=': %q", line)
		}

		fs.Set(k, v)
	}
	if s.Err() != nil {
		return fmt.Errorf("when scanning flagfile: %v", s.Err())
	}
	return nil
}
