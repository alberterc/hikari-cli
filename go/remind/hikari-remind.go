package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/gen2brain/beeep"
	"github.com/spf13/pflag"
)

const RootName = "remind"
const CmdSummary = "Reminds something"

type FlagsDef struct {
	Help    bool
	Summary bool
	Notify  bool
	Command string
}

func bindFlags(flags *FlagsDef) {
	pflag.BoolVarP(&flags.Help, "help", "h", false, fmt.Sprintf("Help for %s", RootName))
	pflag.BoolVar(&flags.Summary, "summary", false, "Show a one-line summary of this command")
	pflag.BoolVar(&flags.Notify, "notify", false, "Show a toast popup notification for the reminder")
	pflag.StringVar(&flags.Command, "command", "", "Run a command")

	createHelp()

}

func createHelp() {
	pflag.Usage = func() {
		fmt.Fprintf(os.Stderr, `%s

Usage:
  %s [flags]

Flags:
`, CmdSummary, RootName)
		pflag.VisitAll(func(f *pflag.Flag) {
			shorthand := fmt.Sprintf("-%s,", f.Shorthand)
			if f.Shorthand == "" {
				shorthand = "    "
			}
			fmt.Fprintf(os.Stderr, "  %-4s--%-10s %s\n", shorthand, f.Name, f.Usage)
		})
	}
}

func main() {
	flags := &FlagsDef{}
	bindFlags(flags)

	beeep.AppName = fmt.Sprintf("%s - cli", RootName)

	// Parse command-line args
	pflag.Parse()

	if flags.Help {
		pflag.Usage()
		return
	}
	if flags.Summary {
		fmt.Println(CmdSummary)
		return
	}
	if flags.Command != "" {
		cmd := exec.Command("powershell", flags.Command)
		out, err := cmd.Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error executing command: %v", err)
			return
		}
		fmt.Fprint(os.Stdout, string(out))

		if flags.Notify {
			beeepErr := beeep.Notify("Command Finished Running", fmt.Sprintf("%s", flags.Command), "")
			if beeepErr != nil {
				fmt.Fprint(os.Stderr, "Toast creation failed")
				return
			}
			fmt.Fprintf(os.Stdout, "'%s' has finished running.", flags.Command)
		}
		return
	}

	// Unknown commands
	extras := pflag.Args()
	if len(extras) > 0 {
		fmt.Fprintf(os.Stderr, "unknown command \"%s\" for \"%s\"", extras[0], RootName)
		return
	}
}
