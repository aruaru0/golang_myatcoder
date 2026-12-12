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

type Employee struct {
	x, v int
}

type Query struct {
	l, r, idx int
}

func main() {
	defer wr.Flush()
	sc.Split(bufio.ScanWords)
	sc.Buffer([]byte{}, math.MaxInt32)
	// this template is new version.
	// use getI(), getS(), getInts(), getF()
	N, Q := getI(), getI()

	emps := make([]Employee, N)
	for i := 0; i < N; i++ {
		emps[i] = Employee{x: getI(), v: getI()}
	}

	// 勤務地座標 X_i の昇順にソート
	sort.Slice(emps, func(i, j int) bool {
		return emps[i].x < emps[j].x
	})

	xs := make([]int, N)
	vs := make([]int, N)
	for i := 0; i < N; i++ {
		xs[i] = emps[i].x
		vs[i] = emps[i].v
	}

	// 評価スコア V_i を座標圧縮
	compV := compressArray(vs)

	// クエリをインデックス区間 [l, r) に変換
	queries := make([]Query, 0, Q)
	ans := make([]int, Q)
	for j := 0; j < Q; j++ {
		L, R := getI(), getI()
		l := lowerBound(xs, L)
		r := upperBound(xs, R)
		if l < r {
			queries = append(queries, Query{l: l, r: r, idx: j})
		} else {
			ans[j] = 0
		}
	}

	// Mo's Algorithm 用のソート（バケットサイズ B）
	B := max(1, int(float64(N)/math.Sqrt(float64(max(1, len(queries))))))
	sort.Slice(queries, func(i, j int) bool {
		bi := queries[i].l / B
		bj := queries[j].l / B
		if bi != bj {
			return bi < bj
		}
		if bi%2 == 1 {
			return queries[i].r > queries[j].r
		}
		return queries[i].r < queries[j].r
	})

	cnt := make([]int, N)
	samePairs := 0

	add := func(idx int) {
		v := compV[idx]
		samePairs += cnt[v]
		cnt[v]++
	}

	remove := func(idx int) {
		v := compV[idx]
		cnt[v]--
		samePairs -= cnt[v]
	}

	curL, curR := 0, 0
	for _, q := range queries {
		for curL > q.l {
			curL--
			add(curL)
		}
		for curR < q.r {
			add(curR)
			curR++
		}
		for curL < q.l {
			remove(curL)
			curL++
		}
		for curR > q.r {
			curR--
			remove(curR)
		}

		m := q.r - q.l
		ans[q.idx] = m*(m+1)/2 - samePairs
	}

	for j := 0; j < Q; j++ {
		out(ans[j])
	}
}
