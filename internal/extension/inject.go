package extension

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/TrueBrain/grainmesh/extension"
)

var (
	ErrMissingGlobalExtension = errors.New("missing global extension")
)

func InjectExtensions(ctx extension.Context, app reflect.Value, fields []ExtensionField, globalExtensions map[reflect.Type]extension.GlobalExtension) error {
	for _, field := range fields {
		if field.GlobalType != nil {
			ext, ok := globalExtensions[field.GlobalType]
			if !ok {
				return fmt.Errorf("%w: %s", ErrMissingGlobalExtension, field.GlobalType)
			}

			target := app.FieldByIndex(field.Index)
			target.Set(reflect.ValueOf(ext))
			continue
		}

		instance, err := field.NilInstance.NewInstance(ctx)
		if err != nil {
			return err
		}

		target := app.FieldByIndex(field.Index)
		target.Set(reflect.ValueOf(instance))
	}

	return nil
}

func StopExtensions(ctx extension.Context, app reflect.Value, fields []ExtensionField) error {
	for _, field := range fields {
		if field.GlobalType != nil {
			continue
		}

		instance := app.FieldByIndex(field.Index).Interface().(extension.Extension)
		if err := instance.Stop(ctx); err != nil {
			return err
		}
	}

	return nil
}
