package middleware

import (
	"fmt"

	"github.com/spf13/cobra"
)

func PreRunLogger(cmd *cobra.Command, args []string) {
	fmt.Printf("🔹 Running command: %s\n", cmd.Name())
}

func PostRunLogger(cmd *cobra.Command, args []string) {
	fmt.Printf("✅ Finished command: %s\n", cmd.Name())
}
