package registries

import (
	"reflect"
)

var RegistryMessageByName = make(map[string]reflect.Type)
var RegistryMessageByType = make(map[reflect.Type]string)

func RegisterMessage(messageType reflect.Type, prefix string) bool {
	name := prefix + "." + messageType.Name()

	RegistryMessageByName[name] = messageType
	RegistryMessageByType[messageType] = name

	return true
}
