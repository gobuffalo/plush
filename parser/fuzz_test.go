package parser

import "testing"

func FuzzParse(f *testing.F) {
	seeds := []string{
		"",
		"hello world",
		"<%= name %>",
		"<%- name -%>",
		"<%# comment %>",
		"<%# unterminated",
		"<% // line comment\n let x = 1 %><%= x %>",
		"<% if (ok) { %>yes<% } else { %>no<% } %>",
		"<% for (i, item) in items { %><%= i %>: <%= item %><% } %>",
		"<% let fn = fn(a, b) { return a + b } %><%= fn(1, 2) %>",
		"<% let h = {a: 1, b: [2, 3]} %><%= h[\"a\"] %>",
		"<%= 1 + 2 * (3 - 4) / 5 %>",
		"<%= \"escaped \\\"quote\\\"\" %>",
		"<%= user.Name %>",
		"<%= a && b || !c %>",
		"<%= x == y && y != z && a <= b && b >= c %>",
		"<%= a ~= \"foo.*\" %>",
		"<%= raw(\"<b>hi</b>\") %>",
		"<% return %>",
		"<%=",
		"<% }",
		"<% for () { %>",
		"<%= (((((1))))) %>",
		"日本語 <%= name %> 🚀",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			return
		}
		_, _ = Parse(input)
	})
}
