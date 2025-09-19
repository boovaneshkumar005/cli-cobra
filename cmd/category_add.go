package cmd

import (
	"fmt"
	"mycli/internals/models"
	"mycli/internals/storage"

	"github.com/spf13/cobra"
)

var (
	categoryName string
)

var categoryAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new category",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := models.Category{Name: categoryName}
		var categories []models.Category
		categories = append(categories, c)
		if err := storage.SaveCategories(categories); err != nil {
			return err
		}
		fmt.Println("✅ Category added:", c.Name)
		return nil
	},
}

func init() {
	categoryCmd.AddCommand(categoryAddCmd)
	categoryAddCmd.Flags().StringVar(&categoryName, "name", "", "Category name (required)")
	categoryAddCmd.MarkFlagRequired("name")
}
