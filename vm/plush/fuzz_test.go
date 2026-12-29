package plush_test

import (
	"testing"

	rootplush "github.com/gobuffalo/plush/v5"
	vmplush "github.com/gobuffalo/plush/v5/vm/plush"
)

type vmFuzzUser struct {
	Name string
	Age  int
	Tags []string
}

func FuzzVMRender(f *testing.F) {
	seeds := []string{
		"",
		"hello world",
		"<%= name %>",
		"<%- name -%>",
		"<%# comment %>",
		"<% // line comment\n let x = 1 %><%= x %>",
		"<% if (flag) { %>yes<% } else { %>no<% } %>",
		"<% for (i, item) in items { %><%= i %>:<%= item %><% } %>",
		"<% for (k, v) in m { %><%= k %>=<%= v %><% } %>",
		"<%= user.Name %> (<%= user.Age %>)",
		"<% let fn = fn(a, b) { return a + b } %><%= fn(1, 2) %>",
		"<%= 1 + 2 * 3 - 4 / 2 %>",
		"<%= len(items) %>",
		"<%= upcase(name) %>",
		"<%= raw(\"<b>ok</b>\") %>",
		"<%# unterminated",
		"<%= user.Tags[0] %>",
		"<%= a ~= \"[a-z]+\" %>",
		"日本語 <%= name %> 🚀",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			return
		}
		ctx := rootplush.NewContextWith(map[string]interface{}{
			"name":  "Plush",
			"flag":  true,
			"a":     "abc",
			"items": []string{"one", "two", "three"},
			"m":     map[string]int{"x": 1, "y": 2},
			"user":  vmFuzzUser{Name: "Alice", Age: 30, Tags: []string{"go", "web"}},
		})
		ctx.WithBudget(rootplush.NewBudget(500))
		_, _ = vmplush.Render(input, ctx)
	})
}
