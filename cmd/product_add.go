package cmd

import (
	"fmt"

	"mycli/internals/models"
	"mycli/internals/storage"

	"github.com/spf13/cobra"
)

var (
	productName  string
	productPrice float64
	productCat   string
)

var productAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new product",
	RunE: func(cmd *cobra.Command, args []string) error {
		p := models.Product{Name: productName, Price: productPrice, Category: productCat}
		var products []models.Product
		products = append(products, p)
		if err := storage.SaveProducts(products); err != nil {
			return err
		}
		fmt.Println("✅ Product added:", p.Name)
		return nil
	},
}

func init() {
	productCmd.AddCommand(productAddCmd)
	productAddCmd.Flags().StringVarP(&productName, "name", "n", "", "Product name (required)")
	productAddCmd.Flags().Float64VarP(&productPrice, "price", "p", 0, "Product price (required)")
	productAddCmd.Flags().StringVarP(&productCat, "category", "c", "", "Product category")
	productAddCmd.MarkFlagRequired("name")
	productAddCmd.MarkFlagRequired("price")
}
