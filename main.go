// L1.12 — собственное множество строк
package main

import "fmt"

func main() {
	// исходные данные
	words := []string{"cat", "cat", "dog", "cat", "tree"}

	// множество
	set := make(map[string]struct{})

	// заполнение множества
	for _, w := range words {
		set[w] = struct{}{}
	}

	// вывод
	fmt.Println("Исходные слова:", words)
	fmt.Print("Множество: { ")

	for w := range set {
		fmt.Print(w, " ")
	}

	fmt.Println("}")
}
