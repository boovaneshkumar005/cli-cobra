package storage

import (
	"encoding/json"
	"errors"
	"mycli/internals/models"
	"os"
	"path/filepath"
	"strconv"
)

var (
	productsFile   = filepath.Join("data", "products.json")
	categoriesFile = filepath.Join("data", "categories.json")
)

// ---------- Helpers ----------
func readJSON(path string, v interface{}) error {
	file, err := os.ReadFile(path)
	if err != nil {
		// If file doesn't exist, initialize empty
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return json.Unmarshal(file, v)
}

func writeJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// ---------- Products ----------
func LoadProducts() ([]models.Product, error) {
	var products []models.Product
	err := readJSON(productsFile, &products)
	return products, err
}

func SaveProducts(products []models.Product) error {
	return writeJSON(productsFile, products)
}

func DeleteProductByID(id string) error {
	products, err := LoadProducts()
	if err != nil {
		return err
	}

	newProducts := []models.Product{}
	found := false
	strId, _ := strconv.Atoi(id)
	for _, p := range products {
		if p.ID == strId {
			found = true
			continue
		}
		newProducts = append(newProducts, p)
	}

	if !found {
		return errors.New("product not found")
	}

	return SaveProducts(newProducts)
}

// ---------- Categories ----------
func LoadCategories() ([]models.Category, error) {
	var categories []models.Category
	err := readJSON(categoriesFile, &categories)
	return categories, err
}

func SaveCategories(categories []models.Category) error {
	return writeJSON(categoriesFile, categories)
}

func DeleteCategoryByID(id string) error {
	categories, err := LoadCategories()
	if err != nil {
		return err
	}

	newCategories := []models.Category{}
	found := false
	catid, _ := strconv.Atoi(id)
	for _, c := range categories {
		if c.ID == catid {
			found = true
			continue
		}
		newCategories = append(newCategories, c)
	}

	if !found {
		return errors.New("category not found")
	}

	return SaveCategories(newCategories)
}
