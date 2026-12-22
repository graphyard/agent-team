package violations

// This file seeds one violation for each linter that lintconfig_test.go expects.
// The missing license header is the goheader violation.

import (
	jsonv2 "encoding/json/v2" // depguard: denied everywhere.
	"os"
)

// counter is package-level mutable state (gochecknoglobals).
var counter int

// init is not allowed (gochecknoinits).
func init() {
	counter++
}

func Undocumented() {} // revive: exported function without a doc comment.

// RemoveIgnored discards an error with a blank assignment (errcheck).
func RemoveIgnored() {
	_ = os.Remove("x")
}

// AssertString uses a type assertion without the ok result (forcetypeassert).
func AssertString(x any) string {
	v := x.(string)

	return v
}

type node struct {
	value int
}

func find() *node {
	return nil
}

// Deref dereferences a nil pointer that find returns (nilaway).
func Deref() int {
	return find().value
}

// Shape is a closed interface.
//
//sumtype:decl
type Shape interface {
	shape()
}

type circle struct{}

func (circle) shape() {}

type square struct{}

func (square) shape() {}

// Name does not handle square (gochecksumtype).
func Name(s Shape) string {
	switch s.(type) {
	case circle:
		return "circle"
	}

	return ""
}

// Marshal uses encoding/json/v2.
func Marshal(v any) ([]byte, error) {
	return jsonv2.Marshal(v)
}

// Reader is an interface.
type Reader interface {
	Read()
}

type reader struct{}

func (reader) Read() {}

// NewReader returns an interface, not the concrete type (ireturn).
func NewReader() Reader {
	return reader{}
}
