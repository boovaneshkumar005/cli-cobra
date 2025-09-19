package cmd

import (
	"fmt"
	"mycli/internals/storage"

	"github.com/spf13/cobra"
)

var productListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all products",
	RunE: func(cmd *cobra.Command, args []string) error {
		products, err := storage.LoadProducts()
		if err != nil {
			return err
		}
		if len(products) == 0 {
			fmt.Println("No products found")
			return nil
		}
		for _, p := range products {
			fmt.Printf("🛒 %d | %s | $%.2f\n", p.ID, p.Name, p.Price)
		}
		return nil
	},
}

func init() {
	productCmd.AddCommand(productListCmd)
}
