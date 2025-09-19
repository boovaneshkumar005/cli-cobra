package cmd

import (
	"fmt"
	"mycli/internals/storage"

	"github.com/spf13/cobra"
)

var deleteID string

var productDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a product by ID",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := storage.DeleteProductByID(deleteID); err != nil {
			return err
		}
		fmt.Println("🗑️ Product deleted:", deleteID)
		return nil
	},
}

func init() {
	productCmd.AddCommand(productDeleteCmd)
	productDeleteCmd.Flags().StringVar(&deleteID, "id", "", "Product ID (required)")
	productDeleteCmd.MarkFlagRequired("id")
}
