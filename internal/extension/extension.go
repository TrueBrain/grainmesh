package extension

import (
	"reflect"
)

type ExtensionField struct {
	Index []int
	Type  reflect.Type
}
