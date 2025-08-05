package main

import (
	"slices"
	"strconv"
	"strings"
)

func isPalindrome(x int) bool {
	if x < 0 {
		return false // палиндромы не бывают отрицательными
	}
	res := strconv.Itoa(x) // конвертация int в string
	for i := 0; i < len(res)/2; i++ {
		if res[i] != res[len(res)-1-i] { // доступ к концу строки
			return false
		}
	}
	return true
}

func convertTemperature(celsius float64) []float64 {
	kelvin := celsius + 273.15
	fahrenheit := celsius*1.80 + 32.00
	ans := []float64{kelvin, fahrenheit}
	return ans
}

func differenceOfSums(n int, m int) int {
	ans := 0
	for i := 1; i <= n; i++ {
		if i%m != 0 {
			ans += i
		} else {
			ans -= i
		}
	}
	return ans
}

func addToArrayForm_v1(num []int, k int) []int { // работает, но упирается в ограничение по int
	x := 0
	st := 1
	for i := len(num) - 1; i >= 0; i-- {
		x += num[i] * st
		st *= 10
	}
	x += k
	value := x
	count := 0
	for temp := value; temp > 0; temp /= 10 {
		count++
	}
	a := make([]int, count)
	st = 1
	for i := count - 1; i >= 0; i-- {
		a[i] = (value / st) % 10
		st *= 10
	}
	return a
}

func addToArrayForm(xs []int, k int) []int {
	var ys []int
	for k > 0 { // переводим число k в массив []
		ys = append(ys, k%10)
		k /= 10
	}
	slices.Reverse(xs) // делаем [] в нужном порядке
	i := 0
	carry := 0
	for i < len(xs) && i < len(ys) { // складываем цифры числа поразрядно
		v := xs[i] + ys[i] + carry
		xs[i] = v % 10
		carry = v / 10 // учитываем перенос
		i++
	}
	for i < len(xs) { // проверяем не осталось ли цифр в бывшем массиве []
		v := xs[i] + carry
		xs[i] = v % 10
		carry = v / 10 // и тут
		i++
	}
	for i < len(ys) { // проверяем не осталось ли цифр в бывшем числа k
		v := ys[i] + carry
		xs = append(xs, v%10)
		carry = v / 10 // и тут
		i++
	}
	if carry != 0 { // добавляем новый разряд если нужно
		xs = append(xs, carry) // как в примере 868+277
	}
	slices.Reverse(xs) // делаем цифры в нужном порядке
	return xs
}

func WordCount(s string) map[string]int {
	arr := strings.Fields(s) // собираем в массив все слова из строки
	counts := make(map[string]int)
	for _, word := range arr {
		counts[word]++
	}
	return counts
}
