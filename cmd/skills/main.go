package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	commands "github.com/sxwebdev/skills/internal/cmd"
	"github.com/urfave/cli/v3"
)

// version is set by release builds: -ldflags "-X main.version=v1.2.3".
var version string

// appVersion falls back to the module version, which `go install ...@v1.2.3`
// records, and then to "dev".
func appVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func main() {
	app := &cli.Command{
		Name:    "skills",
		Usage:   "AI agent skills manager",
		Version: appVersion(),
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "local",
				Aliases: []string{"l"},
				Usage:   "Use project-local skills (auto-detect project root from cwd)",
			},
			&cli.StringFlag{
				Name:    "project",
				Aliases: []string{"p"},
				Usage:   "Use skills in a specific project path",
			},
		},
		Commands: []*cli.Command{
			commands.AddCmd(),
			commands.UseCmd(),
			commands.FindCmd(),
			commands.ListCmd(),
			commands.UpdateCmd(),
			commands.RemoveCmd(),
			commands.InitCmd(),
			commands.DoctorCmd(),
			commands.PromptCmd(),
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
