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

type Pos struct {
	r, c int
}

func add(a, b Pos) Pos {
	a.r += b.r
	a.c += b.c
	return a
}

func sub(a, b Pos) Pos {
	a.r -= b.r
	a.c -= b.c
	return a
}

func main() {
	defer wr.Flush()
	sc.Split(bufio.ScanWords)
	sc.Buffer([]byte{}, math.MaxInt32)

	n, m := getI(), getI()
	s := make([]Pos, n)
	t := make([]Pos, m)
	for i := 0; i < n; i++ {
		s[i] = Pos{getI(), getI()}
	}
	for i := 0; i < m; i++ {
		t[i] = Pos{getI(), getI()}
	}

	sortPos := func(p []Pos) {
		sort.Slice(p, func(i, j int) bool {
			if p[i].r == p[j].r {
				return p[i].c < p[j].c
			}
			return p[i].r < p[j].r
		})
	}

	sortPos(s)
	sortPos(t)

	a := sub(t[0], s[0])
	b := sub(t[m-1], s[n-1])

	u := make(map[Pos]struct{})
	for _, d := range []Pos{a, b} {
		for i := 0; i < n; i++ {
			u[add(s[i], d)] = struct{}{}
		}
	}

	nt := make([]Pos, 0, len(u))
	for k := range u {
		nt = append(nt, k)
	}
	sortPos(nt)

	same := len(t) == len(nt)
	if same {
		for i := 0; i < len(t); i++ {
			if t[i] != nt[i] {
				same = false
				break
			}
		}
	}

	if same {
		out(2)
		out(a.r, a.c)
		out(b.r, b.c)
	} else {
		out(-1)
	}
}
