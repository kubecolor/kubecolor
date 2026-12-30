package command

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/gookit/color"
	"github.com/kubecolor/kubecolor/config"
	"github.com/kubecolor/kubecolor/kubectl"
	"github.com/kubecolor/kubecolor/printer"
	"github.com/mattn/go-colorable"
	"github.com/mattn/go-isatty"
	"github.com/muesli/termenv"
	"github.com/xo/terminfo"
)

var (
	Stdout = colorable.NewColorableStdout()
	Stderr = colorable.NewColorableStderr()
)

type Printers struct {
	FullColoredPrinter printer.Printer
	ErrorPrinter       printer.Printer
}

type pagerPipe struct {
	writer *os.File
	cc     chan struct{}
}

// This is defined here to be replaced in test
var getPrinters = func(subcommandInfo *kubectl.SubcommandInfo, cfg *config.Config, version string) *Printers {
	return &Printers{
		FullColoredPrinter: &printer.KubectlOutputColoredPrinter{
			SubcommandInfo:    subcommandInfo,
			Recursive:         subcommandInfo.Recursive,
			ObjFreshThreshold: cfg.ObjFreshThreshold,
			Theme:             &cfg.Theme,
			KubecolorVersion:  version,
		},
		ErrorPrinter: &printer.StderrPrinter{
			Theme: &cfg.Theme,
		},
	}
}

func Run(rawArgs []string, version string) error {
	cfg, err := ResolveConfig(rawArgs, termenv.DefaultOutput())
	if err != nil {
		return fmt.Errorf("resolve config: %w", err)
	}
	args := cfg.ArgsPassthrough

	// Expand kuberc aliases only to find out what kubectl will run.
	// The original args are still the ones passed to kubectl.
	inspectArgs := kubectl.LoadKuberc(args).ExpandAlias(args)
	subcommandInfo := kubectl.InspectSubcommandInfo(inspectArgs, kubectl.DefaultPluginHandler{})

	slog.Debug("Parsed command", "subcommand", subcommandInfo.Subcommand,
		"supportsColoring", subcommandInfo.SupportsColoring(),
		"supportsPager", subcommandInfo.SupportsPager())

	if subcommandInfo.Subcommand == kubectl.Complete ||
		subcommandInfo.Subcommand == kubectl.CompleteNoDesc {
		return InjectKubecolorCompletions(rawArgs, cfg, subcommandInfo)
	}

	// Run this after injecting completions, so our completions on --kubecolor-version works
	if cfg.ShowKubecolorVersion {
		fmt.Fprintf(os.Stdout, "%s\n", version)
		return nil
	}

	if cfg.Paging == config.PagingAuto && isOutputTerminal() && subcommandInfo.SupportsPager() {
		pipe, err := runPager(cfg.Pager)
		if err != nil {
			err = fmt.Errorf("failed to run pager: %w", err)
			slog.Error(err.Error())
		} else if pipe != nil {
			Stdout = pipe.Writer()
			defer pipe.Close()
		}
	}

	switch {
	// Skip if special subcommand (e.g "kubectl exec")
	case !subcommandInfo.SupportsColoring(),
		// Skip if explicitly setting --force-colors=none
		cfg.ForceColor == ColorLevelNone,
		// Conventional environment variable for disabling colors
		os.Getenv("NO_COLOR") != "",
		// Skip if stdout is not a tty UNLESS --force-colors or $FORCE_COLOR are set
		!isOutputTerminal() && cfg.ForceColor == ColorLevelUnset && os.Getenv("FORCE_COLOR") == "":

		if subcommandInfo.Subcommand == kubectl.Version {
			// continue with custom printer, but without colors
			color.ForceSetColorLevel(terminfo.ColorLevelNone)
		} else {
			// when we shan't colorize, just run command and return
			return execWithoutColors(cfg, args)
		}

	case cfg.ForceColor == ColorLevelAuto || cfg.ForceColor == ColorLevelUnset:
		// gookit/color defaults to 8-bit colors when FORCE_COLOR is set.
		// We don't want this behaviour.
		os.Unsetenv("FORCE_COLOR")
		color.DetectColorLevel()

		if color.TermColorLevel() == terminfo.ColorLevelNone && os.Getenv("COLORTERM") == "" {
			// gookit/color package couldn't determine the color support of the terminal.
			// The user did provide a `--force-colors` setting,
			// so let's just fallback to basic ANSI color codes to be safe.
			color.ForceSetColorLevel(terminfo.ColorLevelBasic)
		}

	default:
		color.ForceSetColorLevel(cfg.ForceColor.TerminfoColorLevel())
	}

	// Computes color code caches, AFTER the [color.DetectColorLevel] and [color.ForceSetColorLevel]
	cfg.Theme.ComputeCache()

	stdoutReader, stderrReader, err := execWithReaders(cfg, args)
	if err != nil {
		return err
	}

	// make buffer to be used in defer recover()
	errBuf := new(bytes.Buffer)
	errBufReader := io.TeeReader(stderrReader, errBuf)

	printers := getPrinters(subcommandInfo, cfg.Config, version)

	wg := &sync.WaitGroup{}

	var closeErr error
	wg.Go(func() {
		defer func() { closeErr = stdoutReader.Close() }()
		defer func() {
			if r := recover(); r != nil {
				slog.Error("Recovered from panic", "error", r)
				os.Stdout.Write(errBuf.Bytes())
			}
		}()

		// This can panic when kubecolor has bug, so recover in defer
		printers.FullColoredPrinter.Print(stdoutReader, Stdout)
	})

	wg.Go(func() {
		defer stderrReader.Close()
		// This will unlikely panic
		printers.ErrorPrinter.Print(errBufReader, Stderr)
	})

	wg.Wait()

	return closeErr
}

func execWithoutColors(config *Config, args []string) error {
	if config.StdinOverride != "" {
		r, err := getStdinOverrideReader(config.StdinOverride)
		if err != nil {
			return err
		}
		defer r.Close()
		_, err = io.Copy(Stdout, r)
		return err
	}

	cmd := exec.Command(config.Kubectl, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = Stdout
	cmd.Stderr = Stderr

	// when should not colorize, just run command and return
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w", &KubectlError{ExitCode: cmd.ProcessState.ExitCode()})
	}

	return nil
}

func execWithReaders(config *Config, args []string) (io.ReadCloser, io.ReadCloser, error) {
	if config.StdinOverride != "" {
		stdout, err := getStdinOverrideReader(config.StdinOverride)
		return stdout, nopReadCloser{}, err
	}

	cmd := exec.Command(config.Kubectl, args...)
	cmd.Stdin = os.Stdin

	// when colorize, capture stdout and err then colorize it
	cmdOut, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}

	cmdErr, err := cmd.StderrPipe()
	if err != nil {
		return nil, nil, err
	}

	if err := cmd.Start(); err != nil {
		var execErr *exec.Error
		if errors.As(err, &execErr) {
			if strings.Contains(execErr.Err.Error(), "executable file not found") {
				return nil, nil, fmt.Errorf("%w; kubectl must be installed to use kubecolor", err)
			}
		}
		return nil, nil, err
	}

	stderr := &stderrReadCloser{ReadCloser: cmdErr, done: make(chan struct{})}
	return &cmdWaitReadCloser{cmd: cmd, stdout: cmdOut, stderrDone: stderr.done}, stderr, nil
}

func getStdinOverrideReader(stdinOverride string) (io.ReadCloser, error) {
	if stdinOverride == "-" {
		return os.Stdin, nil
	}
	file, err := os.Open(stdinOverride)
	if err != nil {
		return nil, fmt.Errorf("read file specified by --kubecolor-stdin: %w", err)
	}
	return file, nil
}

type nopReadCloser struct{}

func (nopReadCloser) Read(b []byte) (int, error) { return 0, io.EOF }

func (nopReadCloser) Close() error { return nil }

// stderrReadCloser closes the done channel when the caller has finished reading stderr.
type stderrReadCloser struct {
	io.ReadCloser
	done chan struct{}
	once sync.Once
}

func (r *stderrReadCloser) Close() error {
	defer r.once.Do(func() { close(r.done) })
	return r.ReadCloser.Close()
}

type cmdWaitReadCloser struct {
	cmd        *exec.Cmd
	stdout     io.ReadCloser
	stderrDone <-chan struct{}

	closed  bool
	lastErr error
}

func (r *cmdWaitReadCloser) Read(b []byte) (int, error) {
	return r.stdout.Read(b)
}

func (r *cmdWaitReadCloser) Close() error {
	if r.closed {
		return r.lastErr
	}
	if err := r.stdout.Close(); err != nil {
		r.lastErr = err
		return err
	}
	// Wait closes the stderr pipe as soon as the command exits,
	// and would discard everything that has not been read from it yet.
	<-r.stderrDone
	if err := r.cmd.Wait(); err != nil {
		r.lastErr = err
		return &KubectlError{ExitCode: r.cmd.ProcessState.ExitCode()}
	}
	r.closed = true
	return nil
}

// Close the pipe and wait until the consumer program exits
func (p pagerPipe) Close() error {
	err := p.writer.Close()
	<-p.cc
	return err
}

func (p pagerPipe) Writer() io.Writer {
	return p.writer
}

func runPager(pager string) (*pagerPipe, error) {
	if pager == "" {
		// No pager is set, so just skip using pager.
		// By default kubecolor defaults to looking up "less" and "more",
		// but if neither exist (such as in our Docker image),
		// then just silently skip pager integration.
		return nil, nil
	}

	pargs := strings.Fields(pager)
	if _, err := exec.LookPath(pargs[0]); err != nil {
		return nil, err
	}
	cmd := exec.Command(pargs[0], pargs[1:]...)

	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd.Stdin = r
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	c := make(chan struct{})
	go func() {
		defer close(c)
		err := cmd.Run()
		if err != nil {
			panic(err)
		}
	}()

	return &pagerPipe{
		writer: w,
		cc:     c,
	}, nil
}

// mocked in unit tests
var isOutputTerminal = func() bool {
	return isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())
}
