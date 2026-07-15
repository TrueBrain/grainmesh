package registries

import (
	"reflect"
	"sync"
)

var (
	registryMu            sync.RWMutex
	registryMessageByName = make(map[string]reflect.Type)
	registryMessageByType = make(map[reflect.Type]string)
)

func RegisterMessage(messageType reflect.Type, prefix string) bool {
	name := prefix + "." + messageType.Name()

	registryMu.Lock()
	defer registryMu.Unlock()

	registryMessageByName[name] = messageType
	registryMessageByType[messageType] = name

	return true
}

func LookupMessageByName(name string) (reflect.Type, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()

	t, ok := registryMessageByName[name]
	return t, ok
}

func LookupMessageByType(t reflect.Type) (string, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()

	name, ok := registryMessageByType[t]
	return name, ok
}
