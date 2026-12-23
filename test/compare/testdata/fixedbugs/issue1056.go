// run

package main

import (
	"errors"
	"fmt"
)

type S struct {
	fs []func(int) int
}

func g() { fmt.Println("g") }

func main() {

	// Functions.
	var fs []func()
	fs = append(fs, func() { fmt.Println("literal") })
	fs = append(fs, g)
	v := func() { fmt.Println("variable") }
	fs = append(fs, v, g)
	for _, f := range fs {
		f()
	}
	n := 10
	var s S
	s.fs = append(s.fs, func(i int) int { n += i; return n })
	fmt.Println(s.fs[0](5), n)

	// Nil functions.
	var f func()
	fs = append(fs[:0], f, nil, g)
	fmt.Println(len(fs))
	fs[2]()

	// Nil interfaces.
	var err error
	errs := append([]error{}, err, nil, errors.New("err"))
	fmt.Println(len(errs), errs[0] == nil, errs[1] == nil, errs[2])
	var i any
	fmt.Println(append([]any{}, i, nil, 3, "a")...)

	// Nil values of other types.
	p := append([]*int{}, nil, &n)
	fmt.Println(p[0] == nil, *p[1])
	ss := append([][]int{}, nil, []int{1, 2})
	fmt.Println(ss, ss[0] == nil)
	m := append([]map[string]int{}, nil, map[string]int{"a": 1})
	fmt.Println(m, m[0] == nil)

	// A function in an interface.
	is := append([]any{}, g)
	is[0].(func())()

}
