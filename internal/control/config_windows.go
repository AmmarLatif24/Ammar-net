package control

import (
	"Ammar-net/internal/schedule"
	"encoding/json"
	"errors"
	"golang.org/x/sys/windows/registry"
)

const path = `SOFTWARE\Ammar-net\Controls`

func get(name, def string) (string, error) {
	k, e := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(e, registry.ErrNotExist) {
		return def, nil
	}
	if e != nil {
		return "", e
	}
	defer k.Close()
	val, _, e := k.GetStringValue(name)
	if errors.Is(e, registry.ErrNotExist) {
		return def, nil
	}
	return val, e
}
func save(name, val string) error {
	k, _, e := registry.CreateKey(registry.LOCAL_MACHINE, path, registry.SET_VALUE|registry.WOW64_64KEY)
	if e != nil {
		return e
	}
	defer k.Close()
	return k.SetStringValue(name, val)
}
func Load() {
	v, e := get("Week", "")
	var w schedule.Week
	if e == nil && json.Unmarshal([]byte(v), &w) == nil && w.Valid() {
		schedule.Activate(w)
	}
}
func storeWeek(w schedule.Week) error {
	data, e := json.Marshal(w)
	if e != nil {
		return e
	}
	if e = save("Week", string(data)); e == nil {
		schedule.Activate(w)
	}
	return e
}
