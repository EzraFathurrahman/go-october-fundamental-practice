package main

import "fmt"

type Product struct {
	Name     string
	Category string
	Price    float64
	Stock    int
}

func InputProduct(product ...Product) []Product {

	var Products []Product

	Products = append(Products, product...)
	return Products
}
func FilterByCategory(products []Product, category string) []Product {
	var categorizedProducts []Product
	for _, product := range products {
		if product.Category == category {
			categorizedProducts = append(categorizedProducts, product)
		}
	}
	return categorizedProducts
}
func Contains(array []string, input string) bool {
	for _, v := range array {
		if v == input {
			return true
		} else {
			return false
		}
	}
	return false
}

func getCategories(products []Product) []string {
	var results []string

	for _, product := range products {
		if !Contains(results, product.Category) {
			results = append(results, product.Category)
		} else {
			continue
		}
	}
	return results
}

func CountProductPerCategories(products []Product) {

	productName := products[0].Category
	Results := make(map[string]int)
	Results[productName] = 0

	for _, product := range products {
		Results[productName] += product.Stock
	}
	fmt.Printf("%v = %v\n", productName, Results[productName])
}

func TotalValue(products []Product) float64 {

	productName := products[0].Category
	Results := make(map[string]float64)
	Results[productName] = 0
	var Value float64 = 0

	for _, product := range products {
		Value += float64(product.Stock) * float64(product.Price)
		Results[productName] += Value
	}

	fmt.Printf("%v = %v\n", productName, Results[productName])
	return Value
}
func MaxValue(TotalValues map[string]float64) {
	var MaxValue float64

	for _, val := range TotalValues {

		if val > MaxValue {
			MaxValue = val
		}

	}
	var MaxProductName string
	for key, _ := range TotalValues {
		if TotalValues[key] == MaxValue {
			MaxProductName = key
		}
	}
	fmt.Printf("Produk termahal: %v (%v)\n", MaxProductName, MaxValue)
}
func MinValue(TotalValues map[string]float64) {
	var MinValue float64

	for _, val := range TotalValues {
		if MinValue == 0 {
			MinValue = val
			continue
		}
		if val < MinValue && MinValue != 0 {
			MinValue = val
		}

	}
	var MinProductName string
	for key, _ := range TotalValues {
		if TotalValues[key] == MinValue {
			MinProductName = key
		}

	}

	fmt.Printf("Produk termurah: %v (%v)", MinProductName, MinValue)
}

func main() {
	var Products []Product

	product1 := Product{"Lifebuoy", "Sabun", 10000, 2}
	product2 := Product{"Chiki", "Makanan", 2000, 5}
	product3 := Product{"Philips", "Lampu", 50000, 1}
	product4 := Product{"chitato", "Makanan", 3000, 7}

	Products = InputProduct(product1, product2, product3, product4)
	categories := getCategories(Products)
	fmt.Printf("Jumlah produk per kategori: \n")
	for _, category := range categories {
		productsPerCategory := FilterByCategory(Products, category)

		CountProductPerCategories(productsPerCategory)

	}

	MinMaxValue := make(map[string]float64)
	fmt.Printf("Total nilai stok per kategori: \n")
	for _, category := range categories {
		productsPerCategory := FilterByCategory(Products, category)

		// print count product per category
		CatTotalValue := TotalValue(productsPerCategory)
		MinMaxValue[category] = CatTotalValue
	}
	fmt.Println("Min Max value array : ", MinMaxValue)
	MaxValue(MinMaxValue)
	MinValue(MinMaxValue)

}
