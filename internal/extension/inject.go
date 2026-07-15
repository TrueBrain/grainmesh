package extension

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/TrueBrain/grainmesh/extension"
)

var (
	ErrMissingExtension = errors.New("missing extension")
	ErrNilExtension     = errors.New("extension returned a nil instance")
)

func InjectExtensions(ctx extension.Context, app reflect.Value, fields []ExtensionField, extensions map[reflect.Type]extension.Extension) error {
	for _, field := range fields {
		ext, ok := extensions[field.Type]
		if !ok {
			return fmt.Errorf("%w: %s", ErrMissingExtension, field.Type)
		}

		instance, err := ext.NewInstance(ctx)
		if err != nil {
			return err
		}
		if instance == nil {
			return fmt.Errorf("%w: %s", ErrNilExtension, field.Type)
		}

		target := app.FieldByIndex(field.Index)
		target.Set(reflect.ValueOf(instance))
	}

	return nil
}

func StopExtensions(ctx extension.Context, app reflect.Value, fields []ExtensionField, extensions map[reflect.Type]extension.Extension) error {
	for _, field := range fields {
		extVal := app.FieldByIndex(field.Index)
		if !extVal.IsValid() || extVal.IsNil() {
			continue
		}

		instance := extVal.Interface().(extension.Extension)
		startupExt := extensions[field.Type]
		if instance == startupExt {
			// This is a global/shared extension, do not stop it.
			continue
		}

		if err := instance.Stop(ctx); err != nil {
			return err
		}
	}

	return nil
}
