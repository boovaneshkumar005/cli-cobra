Here’s a neat **README.md** for your Cobra-based CLI project, including all commands, subcommands, flags, and usage examples:

---

# 🛠️ MyCLI – Product & Category Management CLI

A command-line interface (CLI) built with **Golang & Cobra** for managing products and categories with JSON persistence, configuration management, middleware hooks, and plugin support.

---

## 📦 Features

* **Root Command** – Welcome message and global help
* **Version Command** – Display CLI version
* **About Command** – Display application information
* **Product Management** – Add, list, update, delete products
* **Category Management** – Add, list, delete categories
* **Data Persistence** – Store/load data in JSON files
* **Search & Filter** – Query products by criteria
* **Configuration** – Supports JSON, YAML, TOML, and environment variables
* **Middleware** – Pre/post execution hooks
* **Plugin Architecture** – Extend CLI with plugins

---

## 🚀 Installation

```bash
# Clone repo
git clone https://github.com/yourusername/mycli.git
cd mycli

# Build binary
go build -o mycli

# Run locally
./mycli

# (Optional) Install globally
go install .
```

---

## 📖 Usage

### Root Command

```bash
mycli
```

Displays welcome message and available commands.

```bash
mycli --help
```

Shows auto-generated help text.

---

### Version Command

```bash
mycli version
```

Displays application version.

---

### About Command

```bash
mycli about
```

Displays information about the CLI.

---

## 🛒 Product Management

### Add Product

```bash
mycli product add --name "Laptop" --price 1200 --category "Electronics"
```

### List Products

```bash
mycli product list
```

### Update Product

```bash
mycli product update --id 1 --name "Gaming Laptop" --price 1500
```

### Delete Product

```bash
mycli product delete --id 1
```

---

## 🗂️ Category Management

### Add Category

```bash
mycli category add --name "Electronics"
```

### List Categories

```bash
mycli category list
```

### Delete Category

```bash
mycli category delete --id 1
```

---

## ⚙️ Flags & Arguments

### Global Flags

Available to all commands:

```bash
--config string   # Load custom config file
--verbose         # Enable detailed logs
```

### Command-specific Flags

* `product add` → `--name`, `--price`, `--category`
* `product update` → `--id`, `--name`, `--price`, `--category`
* `product delete` → `--id`
* `category add` → `--name`
* `category delete` → `--id`

### Argument Examples

```bash
mycli product add --name "Phone" --price 600 --category "Mobiles"
mycli product list --category "Electronics"
```

---

## 🔍 Advanced Features

* **Config Management**

  ```bash
  mycli --config ./config.yaml
  ```
* **Middleware Hooks** – Run checks before/after command execution
* **Plugins** – Drop new commands into `/internal/plugins`
* **Environment Variables** – Override configs via ENV

---

## 📂 Project Structure

```
cmd/
 ├── root.go
 ├── version.go
 ├── about.go
 ├── product_add.go
 ├── product_list.go
 ├── product_update.go
 ├── product_delete.go
 ├── category.go
 ├── category_add.go
 ├── category_list.go
 ├── category_delete.go
internal/
 ├── models/
 ├── storage/
 ├── config/
 ├── middleware/
 ├── validator/
 └── plugins/
data/
 ├── products.json
 └── categories.json
```

---

## 🧑‍💻 Examples

```bash
# Add category
mycli category add --name "Furniture"

# Add product
mycli product add --name "Chair" --price 300 --category "Furniture"

# List all products
mycli product list

# Update product
mycli product update --id 2 --name "Office Chair" --price 400

# Delete category
mycli category delete --id 1
```

---

## 📌 Roadmap

* [ ] Search & filter products (`mycli product search`)
* [ ] Export/import products (`--export csv`)
* [ ] Remote API integration
* [ ] Shell autocompletion (`bash`, `zsh`, `fish`)

---

⚡ Built with Go + Cobra

---
