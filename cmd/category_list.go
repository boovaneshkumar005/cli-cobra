package cmd

import (
	"fmt"
	"mycli/internals/storage"

	"github.com/spf13/cobra"
)

var categoryListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all categories",
	RunE: func(cmd *cobra.Command, args []string) error {
		categories, err := storage.LoadCategories()
		if err != nil {
			return err
		}
		if len(categories) == 0 {
			fmt.Println("No categories found")
			return nil
		}
		for _, c := range categories {
			fmt.Println("📂", c.Name)
		}
		return nil
	},
}

func init() {
	categoryCmd.AddCommand(categoryListCmd)
}
