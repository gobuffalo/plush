package plush_test

import (
	"testing"

	"github.com/gobuffalo/plush/v5"
)

type fuzzUser struct {
	Name string
	Age  int
	Tags []string
}

func FuzzRender(f *testing.F) {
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
		ctx := plush.NewContextWith(map[string]interface{}{
			"name":  "Plush",
			"flag":  true,
			"a":     "abc",
			"items": []string{"one", "two", "three"},
			"m":     map[string]int{"x": 1, "y": 2},
			"user":  fuzzUser{Name: "Alice", Age: 30, Tags: []string{"go", "web"}},
		})
		_, _ = plush.RenderWithBudget(input, 500, ctx)
	})
}
