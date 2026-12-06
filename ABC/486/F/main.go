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

type Pair struct {
	x, y int
}

const inf = int(2e18)

func f(l, r int) int {
	a, b := l+r-1, r-l
	if b%2 != 0 {
		a /= 2
	} else {
		b /= 2
	}
	if b != 0 && inf/b < a {
		return inf
	}
	return a * b
}

func solve() {
	n, m := getI(), getI()
	ab := make([]Pair, n)
	for i := 0; i < n; i++ {
		a, b := getI(), getI()
		ab[i] = Pair{a, b}
	}

	sort.Slice(ab, func(i, j int) bool {
		if ab[i].x == ab[j].x {
			return ab[i].y > ab[j].y
		}
		return ab[i].x > ab[j].x
	})

	ans := 0
	judge := func(w int) bool {
		rem := m
		s := make([]Pair, 0)
		for _, e := range ab {
			a, b := e.x, e.y
			r := min(a+b, a+w)
			pr := a
			for len(s) != 0 && s[len(s)-1].x <= r {
				nl, nr := s[len(s)-1].x, s[len(s)-1].y
				s = s[:len(s)-1]
				rem -= f(pr-a, nl-a)
				if rem < 0 {
					return false
				}
				r += nr - nl
				r = min(r, a+w)
				pr = nr
				if r <= nr {
					r = nr
					break
				}
			}
			rem -= f(pr-a, r-a)
			if rem < 0 {
				return false
			}
			s = append(s, Pair{a, r})
		}
		ans = 0
		for _, e := range s {
			l, r := e.x, e.y
			ans += r - l
		}
		ans += rem / w
		return true
	}

	ac, wa := 1, int(1e15)
	for ac+1 < wa {
		wj := (ac + wa) / 2
		if judge(wj) {
			ac = wj
		} else {
			wa = wj
		}
	}
	if wa == 1e15 {
		ac = m + 1
	}
	judge(ac)
	out(ans)
}

func main() {
	defer wr.Flush()
	sc.Split(bufio.ScanWords)
	sc.Buffer([]byte{}, math.MaxInt32)
	// this template is new version.
	// use getI(), getS(), getInts(), getF()
	T := getI()
	for ti := 0; ti < T; ti++ {
		solve()
	}
}
