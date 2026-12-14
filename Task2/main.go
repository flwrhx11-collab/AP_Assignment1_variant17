package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

var ErrEmpty = errors.New("no ratings")

func Mean(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	sum := 0.0
	for i := 0; i < len(xs); i++ {
		sum += xs[i]
	}
	return sum / float64(len(xs)), nil
}

func Median(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	cp := make([]float64, len(xs))
	copy(cp, xs)
	sort.Float64s(cp)

	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid], nil
	}
	return (cp[mid-1] + cp[mid]) / 2.0, nil
}

func MinMax(xs []float64) (lo, hi float64, err error) {
	if len(xs) == 0 {
		return 0, 0, ErrEmpty
	}
	lo = xs[0]
	hi = xs[0]
	for i := 1; i < len(xs); i++ {
		if xs[i] < lo {
			lo = xs[i]
		}
		if xs[i] > hi {
			hi = xs[i]
		}
	}
	return lo, hi, nil
}

func Histogram(xs []float64) [5]int {
	var hist [5]int
	for i := 0; i < len(xs); i++ {
		r := int(math.Round(xs[i]))
		if r >= 1 && r <= 5 {
			hist[r-1]++
		}
	}
	return hist
}

func TopN(xs []float64, n int) []float64 {
	if n <= 0 || len(xs) == 0 {
		return []float64{}
	}
	cp := make([]float64, len(xs))
	copy(cp, xs)
	sort.Float64s(cp)

	if n > len(cp) {
		n = len(cp)
	}

	res := make([]float64, n)
	for i := 0; i < n; i++ {
		res[i] = cp[len(cp)-1-i]
	}
	return res
}

func main() {
	ratings := []float64{4.5, 3, 5, 2.5, 4, 5, 3.5, 1, 4.5}
	fmt.Printf("ratings: %v\n", ratings)

	mean, _ := Mean(ratings)
	median, _ := Median(ratings)
	lo, hi, _ := MinMax(ratings)
	fmt.Printf("mean %.2f, median %.2f, min %g, max %g\n", mean, median, lo, hi)

	hist := Histogram(ratings)
	maxCount := 0
	for i := 0; i < 5; i++ {
		if hist[i] > maxCount {
			maxCount = hist[i]
		}
	}

	for stars := 5; stars >= 1; stars-- {
		count := hist[stars-1]
		label := "stars"
		if stars == 1 {
			label = "star "
		}

		bar := ""
		for i := 0; i < count; i++ {
			bar += "#"
		}
		for i := count; i < maxCount; i++ {
			bar += " "
		}
		fmt.Printf("%d %s | %s %d\n", stars, label, bar, count)
	}

	fmt.Printf("top 3: %v\n", TopN(ratings, 3))
	fmt.Printf("top 20: %v\n", TopN(ratings, 20))
	fmt.Printf("ratings unchanged: %v\n", ratings)

	var empty []float64
	_, err := Mean(empty)
	if err != nil {
		fmt.Printf("Mean(empty): %v\n", err)
	}
	_, err = Median(empty)
	if err != nil {
		fmt.Printf("Median(empty): %v\n", err)
	}
	_, _, err = MinMax(empty)
	if err != nil {
		fmt.Printf("MinMax(empty): %v\n", err)
	}
}
