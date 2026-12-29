package helpers

import (
	"maps"
	"sync"
	"sync/atomic"
)

// HelperMap holds onto helpers and validates they are properly formed.
type HelperMap struct {
	helpers map[string]interface{}
	moot    *sync.Mutex
	version uint64
	latest  atomic.Uint64
}

// NewHelperMap containing all of the "default" helpers from "plush.Helpers".
func NewMap(helpers map[string]interface{}) HelperMap {
	hm := HelperMap{
		helpers: helpers,
		moot:    &sync.Mutex{},
	}

	return hm
}

// Add a new helper to the map. New Helpers will be validated to ensure they
// meet the requirements for a helper:
func (h *HelperMap) Add(key string, helper interface{}) error {
	h.moot.Lock()
	defer h.moot.Unlock()

	if h.helpers == nil {
		h.helpers = map[string]interface{}{}
	}

	h.helpers[key] = helper
	h.version++
	h.latest.Store(h.version)

	return nil
}

// AddMany helpers at the same time.
func (h *HelperMap) AddMany(helpers map[string]interface{}) error {
	for k, v := range helpers {
		err := h.Add(k, v)
		if err != nil {
			return err
		}
	}

	return nil
}

// Helpers returns the underlying list of helpers from the map
func (h HelperMap) Helpers() map[string]interface{} {
	return h.helpers
}

func (h HelperMap) All() map[string]interface{} {
	return h.helpers
}

func (h *HelperMap) Version() uint64 {
	return h.latest.Load()
}

func (h *HelperMap) Snapshot() (map[string]interface{}, uint64) {
	h.moot.Lock()
	defer h.moot.Unlock()

	out := make(map[string]interface{}, len(h.helpers))
	maps.Copy(out, h.helpers)
	return out, h.version
}
