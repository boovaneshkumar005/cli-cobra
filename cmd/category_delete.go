package cmd

import (
	"fmt"
	"mycli/internals/storage"

	"github.com/spf13/cobra"
)

var categoryDeleteName string

var categoryDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a category by name",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := storage.DeleteCategoryByID(categoryDeleteName); err != nil {
			return err
		}
		fmt.Println("🗑️ Category deleted:", categoryDeleteName)
		return nil
	},
}

func init() {
	categoryCmd.AddCommand(categoryDeleteCmd)
	categoryDeleteCmd.Flags().StringVar(&categoryDeleteName, "name", "", "Category name (required)")
	categoryDeleteCmd.MarkFlagRequired("name")
}
