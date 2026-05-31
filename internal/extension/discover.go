package extension

import (
	"reflect"

	"github.com/TrueBrain/grainmesh/extension"
)

var (
	ExtensionType       = reflect.TypeOf((*extension.Extension)(nil)).Elem()
	GlobalExtensionType = reflect.TypeOf((*extension.GlobalExtension)(nil)).Elem()
)

func DiscoverExtensionFields(appType reflect.Type) []ExtensionField {
	var fields []ExtensionField

	var walk func(reflect.Type, []int)
	walk = func(object reflect.Type, lastFieldIndex []int) {
		for fieldIndex := 0; fieldIndex < object.NumField(); fieldIndex++ {
			field := object.Field(fieldIndex)
			fieldType := field.Type
			fieldIndexPath := append(append([]int(nil), lastFieldIndex...), fieldIndex)

			switch fieldType.Kind() {
			case reflect.Struct:
				if field.Anonymous {
					walk(fieldType, fieldIndexPath)
				}

			case reflect.Pointer:
				if fieldType.Elem().Kind() == reflect.Struct && field.Anonymous {
					walk(fieldType.Elem(), fieldIndexPath)
				}

				if fieldType.Implements(ExtensionType) {
					fields = append(fields, ExtensionField{
						Index:       fieldIndexPath,
						NilInstance: reflect.New(fieldType.Elem()).Interface().(extension.Extension),
					})
				}

				if fieldType.Implements(GlobalExtensionType) {
					fields = append(fields, ExtensionField{
						Index:      fieldIndexPath,
						GlobalType: fieldType,
					})
				}
			}
		}
	}
	walk(appType, nil)

	return fields
}
