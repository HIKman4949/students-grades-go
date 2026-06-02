package main

import (
 "bufio"
 "fmt"
 "os"
 "strconv"
 "strings"
)

var (
 meat       = []string{"Курица", "Говядина"}
 dairy      = []string{"Молоко", "Сыр", "Творог"}
 vegetables = []string{"Помидоры", "Огурцы", "Лук"}
)

func printCategoryList(categoryID int) {
 switch categoryID {
 case 1:
  fmt.Println("\n Категория [Мясо]:")
  printSlice(meat)
 case 2:
  fmt.Println("\n Категория [Молочные продукты]:")
  printSlice(dairy)
 case 3:
  fmt.Println("\n Категория [Овощи]:")
  printSlice(vegetables)
 default:
  fmt.Println("\n Ошибка: Неверный номер категории.")
 }
}

func printSlice(slice []string) {
 if len(slice) == 0 {
  fmt.Println("  (Список пуст)")
  return
 }
 for i, item := range slice {
  fmt.Printf("  %d. %s\n", i+1, item)
 }
}

func addItem(categoryID int, itemName string) {
 if itemName == "" {
  fmt.Println("\n Ошибка: Название товара не может быть пустым.")
  return
 }

 switch categoryID {
 case 1:
  meat = append(meat, itemName)
  fmt.Printf("\n Успешно добавлено '%s' в категорию Мясо.\n