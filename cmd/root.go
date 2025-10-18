package cmd
import (
    "fmt"
    "github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
    Use:   "notemgr",
    Short: "Note Manager CLI",
    Long:  "A simple CLI tool to manage your notes",
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Println(err)
    }
}