package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
)

var sc = bufio.NewScanner(os.Stdin)
var wr = bufio.NewWriter(os.Stdout)

func out(x ...interface{}) {
	fmt.Fprintln(wr, x...)
}

func outSlice[T any](s []T) {
	if len(s) == 0 {
		return
	}
	for i := 0; i < len(s)-1; i++ {
		fmt.Fprint(wr, s[i], " ")
	}
	fmt.Fprintln(wr, s[len(s)-1])
}

func getI() int {
	sc.Scan()
	i, e := strconv.Atoi(sc.Text())
	if e != nil {
		panic(e)
	}
	return i
}

func getF() float64 {
	sc.Scan()
	i, e := strconv.ParseFloat(sc.Text(), 64)
	if e != nil {
		panic(e)
	}
	return i
}

func getInts(N int) []int {
	ret := make([]int, N)
	for i := 0; i < N; i++ {
		ret[i] = getI()
	}
	return ret
}

func getS() string {
	sc.Scan()
	return sc.Text()
}

func getStrings(N int) []string {
	ret := make([]string, N)
	for i := 0; i < N; i++ {
		ret[i] = getS()
	}
	return ret
}

// min, max, asub, absなど基本関数
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// min for n entry
func nmin(a ...int) int {
	ret := a[0]
	for _, e := range a {
		ret = min(ret, e)
	}
	return ret
}

// max for n entry
func nmax(a ...int) int {
	ret := a[0]
	for _, e := range a {
		ret = max(ret, e)
	}
	return ret
}

func chmin(a *int, b int) bool {
	if *a < b {
		return false
	}
	*a = b
	return true
}

func chmax(a *int, b int) bool {
	if *a > b {
		return false
	}
	*a = b
	return true
}

func asub(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func abs(a int) int {
	if a >= 0 {
		return a
	}
	return -a
}

func lowerBound(a []int, x int) int {
	idx := sort.Search(len(a), func(i int) bool {
		return a[i] >= x
	})
	return idx
}

func upperBound(a []int, x int) int {
	idx := sort.Search(len(a), func(i int) bool {
		return a[i] > x
	})
	return idx
}

// 値を圧縮した配列を返す
func compressArray(a []int) []int {
	m := make(map[int]int)
	for _, e := range a {
		m[e] = 1
	}
	b := make([]int, 0)
	for e := range m {
		b = append(b, e)
	}
	sort.Ints(b)
	for i, e := range b {
		m[e] = i
	}

	ret := make([]int, len(a))
	for i, e := range a {
		ret[i] = m[e]
	}
	return ret
}

func solve(a []int) int {
	x, y := 0, 0
	calc := func() {
		x, y = 0, 0
		x += a[0] - a[3]
		x += a[5] - a[2]
		y += a[1] - a[4]
		y += a[2] - a[5]
	}
	rot := func(t int) {
		tmp := make([]int, len(a))
		for i := range a {
			tmp[i] = a[(i+t)%len(a)]
		}
		copy(a, tmp)
		calc()
	}

	calc()
	for x < 0 || y < 0 {
		rot(1)
	}
	if a[0] < x {
		for l, r := 0, len(a)-1; l < r; l, r = l+1, r-1 {
			a[l], a[r] = a[r], a[l]
		}
		rot(4)
	}
	return x + y + max(0, y-a[1])
}

func main() {
	defer wr.Flush()
	sc.Split(bufio.ScanWords)
	sc.Buffer([]byte{}, math.MaxInt32)

	s := getS()
	k, w := getI(), getI()

	n := len(s)

	rot := make([]int, k+1)
	llen := make([]int, k+1)
	d := make([][6]int, k+1)

	rot[0] = 0
	llen[0] = 1
	d[0][0] = 1

	fv := func(v, a int) int {
		return (v + a) % 6
	}
	inf := int(2e18)
	add := func(a *int, b int) {
		*a += b
		*a = min(*a, inf)
	}

	for ki := 0; ki < k; ki++ {
		p := &d[ki]
		nd := &d[ki+1]
		v, l := 0, 0
		for cc := 0; cc < n; cc++ {
			c := s[cc]
			if c == 'F' {
				for i := 0; i < 6; i++ {
					add(&nd[fv(v, i)], p[i])
				}
				v = fv(v, rot[ki])
				l += llen[ki]
			}
			if c == 'L' {
				v = fv(v, 1)
				l++
			}
			if c == 'R' {
				v = fv(v, 5)
				l++
			}
			l = min(l, inf)
		}
		rot[ki+1] = v
		llen[ki+1] = l
	}

	a := make([]int, 6)
	{
		v := 0
		for ki := k - 1; ki >= 0; ki-- {
			for cc := 0; cc < n; cc++ {
				c := s[cc]
				if w == 0 {
					break
				}
				if c == 'F' {
					if llen[ki] <= w {
						for i := 0; i < 6; i++ {
							add(&a[fv(v, i)], d[ki][i])
						}
						v = fv(v, rot[ki])
						w -= llen[ki]
					} else {
						break
					}
				}
				if c == 'L' {
					v = fv(v, 1)
					w--
				}
				if c == 'R' {
					v = fv(v, 5)
					w--
				}
			}
		}
		if w == 1 {
			a[v]++
		}
	}

	out(solve(a))
}
