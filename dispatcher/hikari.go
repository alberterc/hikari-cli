package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const RootName = "hikari"

func setCustomUsage(cmd *cobra.Command) {
	cmd.SetUsageFunc(func(c *cobra.Command) error {
		// Usage line
		if c.HasAvailableFlags() {
			usage := "  " + cmd.Use
			flags := ""
			fmt.Fprintln(cmd.OutOrStderr(), "Usage:")
			c.Flags().VisitAll(func(f *pflag.Flag) {
				if f.Shorthand != "" {
					flags += fmt.Sprintf("[-%s | --%s]", f.Shorthand, f.Name)
				} else {
					flags += fmt.Sprintf("[--%s]", f.Name)
				}
			})
			fmt.Fprintf(c.OutOrStderr(), "%s %s <command>\n", usage, flags)
			fmt.Fprintln(c.OutOrStderr())
		}

		// Available commands
		if c.HasAvailableSubCommands() {
			fmt.Fprintln(cmd.OutOrStderr(), "Available Commands:")
			for _, sub := range c.Commands() {
				if sub.IsAvailableCommand() {
					fmt.Fprintf(cmd.OutOrStderr(), "  %-10s %s\n", sub.Name(), sub.Short)
				}
			}
			fmt.Fprintln(c.OutOrStderr())
		}

		// Available flags
		if c.HasAvailableFlags() {
			fmt.Fprintln(c.OutOrStderr(), "Flags: ")
			c.Flags().VisitAll(func(f *pflag.Flag) {
				shorthand := fmt.Sprintf("-%s,", f.Shorthand)
				if f.Shorthand == "" {
					shorthand = "    "
				}
				fmt.Fprintf(c.OutOrStderr(), "  %-4s--%-10s %s\n", shorthand, f.Name, f.Usage)
			})
		}

		return nil
	})
}

func addSubCommands(rootCmd *cobra.Command) {
	exePath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(rootCmd.ErrOrStderr(), "Cannot get executable path: %v\n", err)
		os.Exit(1)
	}
	exeDir := filepath.Dir(exePath)
	subCmdDir := filepath.Join(exeDir, RootName+"-subcmd")
	files, err := os.ReadDir(subCmdDir)
	if err != nil {
		fmt.Fprintf(rootCmd.ErrOrStderr(), "Error reading subcmd directory: %v\n", err)
		os.Exit(1)
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".exe") {
			fileName := strings.TrimSuffix(file.Name(), ".exe")
			subName := strings.TrimPrefix(fileName, RootName+"-")
			subSummary, err := subCmdSummary(subCmdDir, subName)
			if err != nil {
				fmt.Fprintln(rootCmd.ErrOrStderr(), err)
				break
			}
			cmd := &cobra.Command{
				Use:                subName,
				Short:              subSummary,
				DisableFlagParsing: true,
				SilenceUsage:       true,
				RunE: func(cmd *cobra.Command, args []string) error {
					return execSubCmd(subCmdDir, subName, args)
				},
			}
			rootCmd.AddCommand(cmd)
		}
	}
}

func execSubCmd(subCmdDir string, name string, args []string) error {
	exePath := filepath.Join(subCmdDir, RootName+"-"+name+".exe")
	cmd := exec.Command(exePath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}

func execSubCmdCapture(subCmdDir string, name string, args []string) (string, error) {
	exePath := filepath.Join(subCmdDir, RootName+"-"+name+".exe")
	cmd := exec.Command(exePath, args...)

	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func subCmdSummary(subCmdDir string, name string) (string, error) {
	out, err := execSubCmdCapture(subCmdDir, name, []string{"--summary"})
	if err != nil || out == "" {
		return "(no summary available)", err
	}
	return out, nil
}

func main() {
	rootCmd := &cobra.Command{
		Use:           RootName,
		Short:         "A cli dispatcher for Go and Python tools",
		Long:          "A dispatcher that runs Go and Python subcommands",
		SilenceErrors: true,
	}
	rootCmd.SetHelpCommand(&cobra.Command{Hidden: true})
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.PersistentFlags().BoolP("help", "h", false, fmt.Sprintf("Help for %s", RootName))

	setCustomUsage(rootCmd)
	addSubCommands(rootCmd)

	if err := rootCmd.Execute(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}

		fmt.Fprintln(rootCmd.ErrOrStderr(), "error: "+err.Error())
		os.Exit(1)
	}
}
