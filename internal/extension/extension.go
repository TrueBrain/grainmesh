package extension

import (
	"reflect"

	"github.com/TrueBrain/grainmesh/extension"
)

type ExtensionField struct {
	Index       []int
	NilInstance extension.Extension // Only set for non-global extensions
	GlobalType  reflect.Type        // Only set for global extensions
}
