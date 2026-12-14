package testdata

import "unsafe"

type InvalidTag struct {
	Flag string `builder:'bla'"`
}

type InvalidOption struct {
	SimpleOption string `builder:"invalid_option"`
	EqualOption  string `builder:"equal_option=prop"`
}

type ElidedCompositeLit struct {
	ElidedLen [unsafe.Sizeof([1]struct{ A int64 }{{1}})]byte
}

type unexported struct {
	unexported bool
}
