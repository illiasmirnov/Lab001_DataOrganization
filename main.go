package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Employee struct {
	Name   string
	Salary float64
	Stage  int
}
type Input struct {
	A, B int64
	Unit int
	Mass float64

	Array, Insert []int
	K, Key        int
	Matrix        [][]int
	Text          string
	Employees     []Employee
	Lines         []string
}

func sum(a, b int64) (*big.Int, bool) {
	s := new(big.Int).Add(big.NewInt(a), big.NewInt(b))
	return s, s.Cmp(big.NewInt(32767)) > 0
}
func kg(unit int, mass float64) (float64, error) {
	factors := map[int]float64{1: 1e-6, 2: 1e-3, 3: 1, 4: 100, 5: 1000}
	f, ok := factors[unit]
	if !ok || mass < 0 || math.IsNaN(mass) || math.IsInf(mass, 0) || math.IsInf(mass*f, 0) {
		return 0, errors.New("некоректна одиниця або маса")
	}
	return f * mass, nil
}

// table обчислює 48 вузлів без накопичення похибки кроку.
func table() ([48]float64, int) {
	var values [48]float64
	count := 0
	for i := range values {
		x := float64(3+i) / 10
		values[i] = math.Cos(x*x) * math.Exp(-x)
		if values[i] < 0 {
			count++
		}
	}
	return values, count
}
func removeMax(a []int) ([]int, error) {
	if len(a) == 0 {
		return nil, errors.New("масив порожній")
	}
	idx := 0
	for i, v := range a {
		if v > a[idx] {
			idx = i
		}
	}
	r := append([]int{}, a[:idx]...)
	return append(r, a[idx+1:]...), nil
}
func insertAt(a, values []int, k int) ([]int, error) {
	if k < 1 || k > len(a)+1 {
		return nil, errors.New("К поза межами масиву")
	}
	r := append([]int{}, a[:k-1]...)
	r = append(r, values...)
	return append(r, a[k-1:]...), nil
}
func parity(a []int) []int {
	r := make([]int, 0, len(a))
	for _, v := range a {
		if v%2 == 0 {
			r = append(r, v)
		}
	}
	for _, v := range a {
		if v%2 != 0 {
			r = append(r, v)
		}
	}
	return r
}
func findKey(a []int, key int) []int {
	var r []int
	for i, v := range a {
		if v == key {
			r = append(r, i+1)
		}
	}
	return r
}
func negativeMultiples(rows [][]int) (map[int]int, error) {
	if len(rows) == 0 || len(rows[0]) == 0 {
		return nil, errors.New("матриця порожня")
	}
	r := map[int]int{}
	for i, row := range rows {
		if len(row) != len(rows[0]) {
			return nil, errors.New("матриця має бути прямокутною")
		}
		all := true
		count := 0
		for _, v := range row {
			if v%3 != 0 {
				all = false
			}
			if v < 0 && v%3 == 0 {
				count++
			}
		}
		if all {
			r[i+1] = count
		}
	}
	return r, nil
}
func words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '\'' && r != '’' })
}
func sortByLength(s string) []string {
	w := words(s)
	sort.SliceStable(w, func(i, j int) bool { return utf8.RuneCountInString(w[i]) < utf8.RuneCountInString(w[j]) })
	return w
}
func senior(e []Employee) []Employee {
	var r []Employee
	for _, v := range e {
		if v.Stage > 10 && v.Salary > 15000 {
			r = append(r, v)
		}
	}
	return r
}
func removeLongest(a []string) []string {
	if len(a) == 0 {
		return nil
	}
	idx := 0
	for i, v := range a {
		if utf8.RuneCountInString(v) > utf8.RuneCountInString(a[idx]) {
			idx = i
		}
	}
	return append(append([]string{}, a[:idx]...), a[idx+1:]...)
}
func run(in Input) error {
	fmt.Println("Лабораторна робота №1 — варіант 19")
	fmt.Println("\n1. Перевірка переповнення")
	s, overflow := sum(in.A, in.B)
	if overflow {
		fmt.Println("Переповнення: сума перевищує 32767")
	} else {
		fmt.Println("Сума:", s)
	}
	fmt.Println("\n2. Перетворення маси")
	m, e := kg(in.Unit, in.Mass)
	if e != nil {
		return e
	}
	fmt.Printf("Маса: %.9g кг\n", m)
	fmt.Println("\n3. Таблиця y = cos(x²) · exp(−x)")
	values, count := table()
	fmt.Println(" x   |       y")
	for i, y := range values {
		fmt.Printf("%4.1f | % .9f\n", float64(i+3)/10, y)
	}
	fmt.Printf("Від’ємних значень: %d із %d\n", count, len(values))
	fmt.Println("\n4. Одновимірний масив")
	fmt.Println("Початковий:", in.Array)
	a, e := removeMax(in.Array)
	if e != nil {
		return e
	}
	fmt.Println("Без першого максимуму:", a)
	a, e = insertAt(a, in.Insert, in.K)
	if e != nil {
		return e
	}
	fmt.Println("Після вставки:", a)
	a = parity(a)
	fmt.Println("Парні перед непарними:", a)
	fmt.Println("Номери елементів із ключем:", findKey(a, in.Key))
	fmt.Println("\n5. Двовимірний масив")
	for _, row := range in.Matrix {
		fmt.Println(row)
	}
	r, e := negativeMultiples(in.Matrix)
	if e != nil {
		return e
	}
	for i := 1; i <= len(in.Matrix); i++ {
		if v, ok := r[i]; ok {
			fmt.Printf("Рядок %d: %d від'ємних кратних 3\n", i, v)
		}
	}
	if len(r) == 0 {
		fmt.Println("Відповідних рядків немає")
	}
	fmt.Println("\n6. Сортування слів за довжиною")
	fmt.Println(strings.Join(sortByLength(in.Text), " "))
	fmt.Println("\n7. Масив структур")
	fmt.Println("Співробітники зі стажем >10 і зарплатою >15000:")
	for _, v := range senior(in.Employees) {
		fmt.Printf("%s | %.2f грн | %d років\n", v.Name, v.Salary, v.Stage)
	}
	fmt.Println("Рядки без найдовшого:", removeLongest(in.Lines))
	return nil
}
func main() {
	path := "input.json"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	data, e := os.ReadFile(path)
	var in Input
	if e == nil {
		e = json.Unmarshal(data, &in)
	}
	if e == nil {
		e = run(in)
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, "Помилка:", e)
		os.Exit(1)
	}
}
