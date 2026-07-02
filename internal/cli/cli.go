package cli

import "fmt"

// App represents the CLI application.
type App struct{}

// NewApp creates a new instance of the application.
func NewApp() *App {
	return &App{}
}

// Run executes the application with the given arguments.
func (a *App) Run(args []string) error {
	fmt.Println("Tynex CLI Foundation")
	return nil
}
