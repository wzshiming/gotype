package generics

// Generic type with single type parameter
// String:"Box[T any]"
// NumTypeParam:"1"
// To:"TypeParam:0" Name:"T" Kind:"TypeParam" String:"T any"
// To:"TypeParam:0,Constraint" Name:"any"
type Box[T any] struct {
	Value T
}

// Generic type with constraint
// String:"Comparable[T comparable]"
// NumTypeParam:"1"
// To:"TypeParam:0" Name:"T" Kind:"TypeParam" String:"T comparable"
// To:"TypeParam:0,Constraint" Name:"comparable"
type Comparable[T comparable] struct {
	Value T
}

// Generic type with multiple type parameters
// String:"Pair[K comparable, V any]"
// NumTypeParam:"2"
// To:"TypeParam:0" Name:"K" Kind:"TypeParam" String:"K comparable"
// To:"TypeParam:0,Constraint" Name:"comparable"
// To:"TypeParam:1" Name:"V" Kind:"TypeParam" String:"V any"
// To:"TypeParam:1,Constraint" Name:"any"
// To:"Field:0,Elem" Name:"K" Kind:"TypeParam"
// To:"Field:1,Elem" Name:"V" Kind:"TypeParam"
// NumMethod:"2"
// To:"MethodByName:First" Name:"First" Kind:"Declaration"
// To:"MethodByName:First,Declaration" NumTypeParam:"0" NumOut:"1"
// To:"MethodByName:First,Declaration,Out:0,Declaration" Name:"First" Kind:"TypeParam" String:"First"
// To:"MethodByName:First,Declaration,Out:0,Declaration,Constraint" Name:"comparable"
// To:"MethodByName:Convert,Declaration" NumTypeParam:"2" String:"func[NK comparable, NV any](fk, fv) (_)"
// To:"MethodByName:Convert,Declaration,TypeParam:0" Name:"NK" Kind:"TypeParam" String:"NK comparable"
// To:"MethodByName:Convert,Declaration,TypeParam:1" Name:"NV" Kind:"TypeParam" String:"NV any"
// To:"MethodByName:Convert,Declaration,In:0,Declaration,In:0,Declaration" Name:"K" Kind:"TypeParam"
// To:"MethodByName:Convert,Declaration,In:0,Declaration,In:0,Declaration,Constraint" Name:"comparable"
// To:"MethodByName:Convert,Declaration,In:0,Declaration,Out:0,Declaration" Name:"NK" Kind:"TypeParam"
// To:"MethodByName:Convert,Declaration,In:1,Declaration,In:0,Declaration,Constraint" Name:"any"
// To:"MethodByName:Convert,Declaration,Out:0,Declaration" Name:"Pair" Kind:"Struct"
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

// Method on a generic type, the receiver type parameter names
// need not match the ones of the type declaration.
func (p Pair[First, _]) First() First {
	return p.Key
}

// Generic method on a generic type
func (p *Pair[K, V]) Convert[NK comparable, NV any](fk func(K) NK, fv func(V) NV) Pair[NK, NV] {
	return Pair[NK, NV]{Key: fk(p.Key), Value: fv(p.Value)}
}

// Generic type whose underlying type is a slice
// String:"List[E any]"
// Kind:"Slice"
// NumTypeParam:"1"
// To:"Elem" Name:"E" Kind:"TypeParam" String:"E"
// To:"Elem,Constraint" Name:"any"
// NumMethod:"3"
// To:"MethodByName:Len,Declaration" NumTypeParam:"0" String:"func() (_)"
// To:"MethodByName:Push,Declaration,In:0,Declaration" Name:"E" Kind:"TypeParam"
// To:"MethodByName:Apply,Declaration" NumTypeParam:"1" String:"func[F any](f) (_)"
// To:"MethodByName:Apply,Declaration,TypeParam:0" Name:"F" Kind:"TypeParam" String:"F any"
// To:"MethodByName:Apply,Declaration,TypeParam:0,Constraint" Name:"any"
// To:"MethodByName:Apply,Declaration,In:0,Declaration,In:0,Declaration" Name:"E" Kind:"TypeParam"
// To:"MethodByName:Apply,Declaration,In:0,Declaration,Out:0,Declaration" Name:"F" Kind:"TypeParam"
// To:"MethodByName:Apply,Declaration,Out:0,Declaration" Name:"List" Kind:"Slice"
type List[E any] []E

// Len returns the number of elements.
func (l List[E]) Len() int {
	return len(l)
}

// Push appends v to the list.
func (l *List[E]) Push(v E) {
	*l = append(*l, v)
}

// Apply returns the list obtained from applying f to each element of l.
func (l List[E]) Apply[F any](f func(E) F) List[F] {
	r := make(List[F], len(l))
	for i, x := range l {
		r[i] = f(x)
	}
	return r
}

// Non-generic type with a generic method
// Kind:"Slice"
// NumTypeParam:"0"
// NumMethod:"1"
// To:"MethodByName:Convert,Declaration" NumTypeParam:"1" String:"func[T any](f) (_)"
// To:"MethodByName:Convert,Declaration,TypeParam:0" Name:"T" Kind:"TypeParam" String:"T any"
// To:"MethodByName:Convert,Declaration,In:0,Declaration,Out:0,Declaration" Name:"T" Kind:"TypeParam"
// To:"MethodByName:Convert,Declaration,Out:0,Declaration" Kind:"Slice"
// To:"MethodByName:Convert,Declaration,Out:0,Declaration,Elem" Name:"T" Kind:"TypeParam"
type Ints []int

// Convert converts each element of s with f.
func (s Ints) Convert[T any](f func(int) T) []T {
	r := make([]T, 0, len(s))
	for _, x := range s {
		r = append(r, f(x))
	}
	return r
}

// Package level type with the same name as a type parameter
// NumMethod:"1"
type T struct{}

// Method of the package level type T
func (T) Method() {}

// Type parameter shadowing the package level type T
// To:"Declaration,In:0,Declaration" Name:"T" Kind:"TypeParam" NumMethod:"0"
func Shadow[T any](v T) {}

// Generic function
// String:"Max[T comparable]"
// To:"Declaration" NumTypeParam:"1" String:"func[T comparable](a, b) (_)"
// To:"Declaration,TypeParam:0" Name:"T" Kind:"TypeParam" String:"T comparable"
// To:"Declaration,TypeParam:0,Constraint" Name:"comparable"
func Max[T comparable](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Generic function with multiple type parameters
// String:"Map[K comparable, V any]"
// To:"Declaration" NumTypeParam:"2" String:"func[K comparable, V any](m, f) (_)"
// To:"Declaration,TypeParam:0" Name:"K" Kind:"TypeParam" String:"K comparable"
// To:"Declaration,TypeParam:0,Constraint" Name:"comparable"
// To:"Declaration,TypeParam:1" Name:"V" Kind:"TypeParam" String:"V any"
// To:"Declaration,TypeParam:1,Constraint" Name:"any"
func Map[K comparable, V any](m map[K]V, f func(V) V) map[K]V {
	result := make(map[K]V)
	for k, v := range m {
		result[k] = f(v)
	}
	return result
}

// Custom interface constraint
type Stringer interface {
	String() string
}

// Generic type with custom interface constraint
// String:"StringableBox[T Stringer]"
// NumTypeParam:"1"
// To:"TypeParam:0" Name:"T" Kind:"TypeParam" String:"T Stringer"
// To:"TypeParam:0,Constraint" Name:"Stringer" Kind:"Interface"
type StringableBox[T Stringer] struct {
	Value T
}

// Generic function with custom interface constraint
// String:"Stringify[T Stringer]"
// To:"Declaration" NumTypeParam:"1" String:"func[T Stringer](value) (_)"
// To:"Declaration,TypeParam:0" Name:"T" Kind:"TypeParam" String:"T Stringer"
// To:"Declaration,TypeParam:0,Constraint" Name:"Stringer" Kind:"Interface"
func Stringify[T Stringer](value T) string {
	return value.String()
}
