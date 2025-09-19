package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var aboutCmd = &cobra.Command{
	Use:   "about",
	Short: "Display application information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("MyCLI - A demo CLI tool for managing products and categories using Cobra")
	},
}
