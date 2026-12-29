package hctx

import maps0 "maps"

// Map is a standard map[string]interface{}
// for use throughout the helper packages.
type Map map[string]any

// Merge creates a single Map from any
// number of Maps. Latter key/value pairs
// will overwrite earlier pairs.
func Merge(maps ...Map) Map {
	mx := map[string]any{}
	for _, m := range maps {
		maps0.Copy(mx, m)
	}
	return mx
}
