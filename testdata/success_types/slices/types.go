package testdata

import (
	"context"
	"unsafe"
)

//go:generate ../../../go-builder-generator generate -f types.go -s ArrayAndSlice -d builders

type Int64Alias int64

var SumInts = sumInts

var IntSlice = intSlice

func sumInts(first int, nums ...int) int { return len(nums) + 1 }

var intSlice = []int{1, 2, 3}

type Pair struct{ A, B int64 }

type pair struct{ a int64 }

var IntArray [3]int

type ArrayAndSlice struct {
	ArrayField         [10]int64
	ArrayFieldAlias    [10]Int64Alias
	ArrayFieldPtrAlias *[10]*Int64Alias
	ArrayFieldWithPkg  [10]context.Context

	ArrayBinaryLen         [2 * 3]int64
	ArrayCallLen           [unsafe.Sizeof(uint64(0))]byte
	ArrayCallEllipsisLen   [unsafe.Sizeof(SumInts(55, IntSlice...))]byte
	ArrayCallUnexportedLen [unsafe.Sizeof(sumInts(63, intSlice...))]byte
	ArrayCompositeLitLen   [unsafe.Sizeof(Pair{})]byte
	ArrayBuiltinLen        [max(2, 3)]byte

	ArrayBuiltinVarLen             [len(IntArray) + cap(IntArray)]byte
	ArrayCompositeLitEltsLen       [unsafe.Sizeof([2]Int64Alias{1, 2})]byte
	ArrayCompositeLitPkgLen        [unsafe.Sizeof([1]context.Context{})]byte
	ArrayCompositeLitUnexportedLen [unsafe.Sizeof(pair{})]byte
	MixedBlank, _                  int64

	ArrayCompositeLitPtrLen           [unsafe.Sizeof(&Pair{})]byte
	ArrayCompositeLitExportedEltLen   [unsafe.Sizeof([1][]int{IntSlice})]byte
	ArrayCompositeLitUnexportedEltLen [unsafe.Sizeof([1][]int{intSlice})]byte

	_ [64 - unsafe.Sizeof(Pair{})%64]byte

	IgnoredUnsupported [unsafe.Sizeof(func() {})]byte `builder:"ignore"`

	SliceField          []int64
	SliceFieldAlias     []Int64Alias
	SliceFieldAliasChan []chan<- Int64Alias
	SliceFieldPtrAlias  *[]*Int64Alias
	SliceFieldWithPkg   []context.Context
}
