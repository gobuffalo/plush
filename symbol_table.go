package plush

// SymbolTable represents a scope
type SymbolTable struct {
	vars   map[int]any
	parent *SymbolTable
	// Interning system
	localInterner  *InternTable
	globalInterner *InternTable
}

var rootContextLocalInterner = NewInternTable()

// NewScope creates a new scope with an optional parent
func NewScope(parent *SymbolTable) *SymbolTable {
	return newScopeWithCapacity(parent, 0)
}

func newScopeWithCapacity(parent *SymbolTable, capacity int) *SymbolTable {
	if parent == nil {
		global := newInternTableWithCapacity(capacity)
		local := newInternTableWithCapacity(capacity)
		return &SymbolTable{
			vars:           make(map[int]any, capacity),
			parent:         nil,
			globalInterner: global,
			localInterner:  local,
		}
	}

	// Inherit interning from parent
	return &SymbolTable{
		vars:           make(map[int]any, capacity),
		parent:         parent,
		globalInterner: parent.globalInterner,
		localInterner:  parent.localInterner,
	}
}

func newRootScopeFromMap(data map[string]any) *SymbolTable {
	capacity := len(data)
	scope := &SymbolTable{
		vars:           make(map[int]any, capacity),
		parent:         nil,
		globalInterner: rootContextLocalInterner,
		localInterner:  rootContextLocalInterner,
	}
	rootContextLocalInterner.mw.Lock()
	defer rootContextLocalInterner.mw.Unlock()
	for name, value := range data {
		if value == nil {
			continue
		}
		id := rootContextLocalInterner.internUnsafe(name)
		scope.vars[id] = value
	}
	return scope
}

// Declare adds or updates a variable in the current scope
func (s *SymbolTable) Declare(name string, value any) {
	if value == nil {
		return
	}
	id := s.localInterner.Intern(name)
	s.vars[id] = value
}

func (s *SymbolTable) DeclareID(id int, value any) {
	if value == nil {
		return
	}
	s.vars[id] = value
}

// Assign searches outer scopes and updates an existing variable
func (s *SymbolTable) Assign(name string, value any) bool {
	var id int
	var ok bool

	isLocal := false

	// Try local interner first
	if id, ok = s.localInterner.Lookup(name); !ok {
		// Then try global interner
		if id, ok = s.globalInterner.Lookup(name); !ok {
			return false
		}
	} else {
		isLocal = true
	}

	firstK := 0
	for curr := s; curr != nil; curr = curr.parent {
		//Skip if we know it's not in the first local scope
		if !isLocal && firstK == 0 {
			firstK += 1
			continue
		}
		if _, exists := curr.vars[id]; exists {
			curr.vars[id] = value
			return true
		}
	}

	return false
}

func (s *SymbolTable) AssignID(id int, value any) bool {
	for curr := s; curr != nil; curr = curr.parent {
		if _, exists := curr.vars[id]; exists {
			curr.vars[id] = value
			return true
		}
	}
	return false
}

// Has finds the value of a variable
func (s *SymbolTable) Has(name string) bool {
	var id int
	var ok bool

	isLocal := false
	// Try local first
	if id, ok = s.localInterner.Lookup(name); !ok {
		// Try global if not found locally
		if id, ok = s.globalInterner.Lookup(name); !ok {
			return false
		}
	} else {
		isLocal = true
	}

	firstK := 0
	// Only one walk through the scope chain, using the ID we found
	for curr := s; curr != nil; curr = curr.parent {
		//Skip if we know it's not in the first local scope
		if !isLocal && firstK == 0 {
			firstK += 1
			continue
		}
		if _, exists := curr.vars[id]; exists {
			return true
		}
	}

	return false
}

// Resolve finds the value of a variable
func (s *SymbolTable) Resolve(name string) (any, bool) {
	var id int
	var ok bool

	isLocal := false
	// Try local first
	if id, ok = s.localInterner.Lookup(name); !ok {
		// Try global if not found locally
		if id, ok = s.globalInterner.Lookup(name); !ok {
			return nil, false
		}
	} else {
		isLocal = true
	}

	firstK := 0
	// Only one walk through the scope chain, using the ID we found
	for curr := s; curr != nil; curr = curr.parent {
		//Skip if we know it's not in the first local scope
		if !isLocal && firstK == 0 {
			firstK += 1
			continue
		}
		if val, exists := curr.vars[id]; exists {
			return val, true
		}
	}

	return nil, false
}

func (s *SymbolTable) ResolveID(id int) (any, bool) {
	for curr := s; curr != nil; curr = curr.parent {
		if val, exists := curr.vars[id]; exists {
			return val, true
		}
	}
	return nil, false
}

func (s *SymbolTable) localSnapshot() map[string]any {
	if s == nil || len(s.vars) == 0 {
		return nil
	}
	out := make(map[string]any, len(s.vars))
	for id, value := range s.vars {
		name, ok := s.SymbolName(id)
		if !ok {
			continue
		}
		out[name] = value
	}
	return out
}

func (s *SymbolTable) SymbolName(id int) (string, bool) {
	if s == nil || s.localInterner == nil {
		return "", false
	}
	return s.localInterner.Name(id)
}
