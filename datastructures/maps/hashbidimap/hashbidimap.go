
package hashbidimap

import (
	"fmt"
	"../../maps"
	"../../maps/hashmap"
)

func assertMapImplementation() {
	var _ maps.BidiMap = (*Map)(nil)
}


type Map struct {
	forwardMap hashmap.Map
	inverseMap hashmap.Map
}


func New() *Map {
	return &Map{*hashmap.New(), *hashmap.New()}
}


func (m *Map) Put(key interface{}, value interface{}) {
	if valueByKey, ok := m.forwardMap.Get(key); ok {
		m.inverseMap.Remove(valueByKey)
	}
	if keyByValue, ok := m.inverseMap.Get(value); ok {
		m.forwardMap.Remove(keyByValue)
	}
	m.forwardMap.Put(key, value)
	m.inverseMap.Put(value, key)
}


func (m *Map) Get(key interface{}) (value interface{}, found bool) {
	return m.forwardMap.Get(key)
}


func (m *Map) GetKey(value interface{}) (key interface{}, found bool) {
	return m.inverseMap.Get(value)
}


func (m *Map) Remove(key interface{}) {
	if value, found := m.forwardMap.Get(key); found {
		m.forwardMap.Remove(key)
		m.inverseMap.Remove(value)
	}
}


func (m *Map) Empty() bool {
	return m.Size() == 0
}


func (m *Map) Size() int {
	return m.forwardMap.Size()
}


func (m *Map) Keys() []interface{} {
	return m.forwardMap.Keys()
}


func (m *Map) Values() []interface{} {
	return m.inverseMap.Keys()
}


func (m *Map) Clear() {
	m.forwardMap.Clear()
	m.inverseMap.Clear()
}


func (m *Map) String() string {
	str := "HashBidiMap\n"
	str += fmt.Sprintf("%v", m.forwardMap)
	return str
}
