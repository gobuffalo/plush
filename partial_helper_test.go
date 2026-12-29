package plush_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gobuffalo/plush/v5"
	"github.com/gobuffalo/plush/v5/helpers/hctx"
	"github.com/gobuffalo/plush/v5/helpers/meta"
	"github.com/stretchr/testify/require"
)

func Test_Partial_Helper_Nil_Context(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{}

	html, err := plush.PartialHelper(name, data, help)
	r.Error(err)
	r.Contains(err.Error(), "invalid context")
	r.Equal("", string(html))
}

func Test_Partial_Helper_Blank_Context(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}

	html, err := plush.PartialHelper(name, data, help)
	r.Error(err)
	r.Contains(err.Error(), "could not find")
	r.Equal("", string(html))
}

func Test_Partial_Helper_Invalid_Feeder(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("partialFeeder", "me-rong")

	html, err := plush.PartialHelper(name, data, help)
	r.Error(err)
	r.Contains(err.Error(), "could not find")
	r.Equal("", string(html))
}

func Test_Partial_Helper_Nested_Partial_Path_Handling(t *testing.T) {
	r := require.New(t)
	gg := meta.TemplateFileKey
	partials := map[string]string{
		"partials/code-1.plush.html": `<%= partial("testing/code-2.plush.html") %>`,
		"testing/code-2.plush.html":  `<%= partial("testing/code-3.plush.html") %>`,
		"testing/code-3.plush.html":  `CODE3 PRINT <%= ` + gg + ` %>`,
	}
	partialFeeder := func(name string) (string, error) {
		return partials[name], nil
	}

	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("partialFeeder", partialFeeder)
	help.Set(meta.TemplateBaseFileNameKey, "path/record_listing")
	help.Set(meta.TemplateFileKey, "/fake/templates/path/record_listing.html")
	help.Set(meta.TemplateExtensionKey, "html")

	html, err := plush.Render(`<%= partial("partials/code-1.plush.html") %>`, help)
	r.NoError(err)
	normalized := strings.ReplaceAll(html, "\\", "/")
	r.Equal("CODE3 PRINT /fake/templates/testing/code-3.plush.html", normalized)
}

func Test_Partial_Helper_Error_Includes_Parent_And_Partial_Filenames(t *testing.T) {
	ctx := plush.NewContextWith(map[string]any{
		"partialFeeder": func(name string) (string, error) {
			require.Equal(t, "partials/row.plush", name)
			return "first\n<%= missing %>", nil
		},
	})
	ctx.Set(meta.TemplateBaseFileNameKey, "layout")
	ctx.Set(meta.TemplateFileKey, "layout.plush")
	ctx.Set(meta.TemplateExtensionKey, "plush")

	_, err := plush.RenderInterpreter("<p>top</p>\n<%= partial(\"partials/row.plush\") %>", ctx)
	require.Error(t, err)
	require.EqualError(t, err, `layout.plush:2:partials/row.plush:2: "missing": unknown identifier`)
}

func Test_Partial_Helper_Invalid_Feeder_Function(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("partialFeeder", func(string) string {
		return "me-rong"
	})

	html, err := plush.PartialHelper(name, data, help)
	r.Error(err)
	r.Contains(err.Error(), "could not find")
	r.Equal("", string(html))
}

func Test_Partial_Helper_Feeder_Error(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("partialFeeder", func(string) (string, error) {
		return "", fmt.Errorf("me-rong")
	})

	_, err := plush.PartialHelper(name, data, help)
	r.Error(err)
	r.Contains(err.Error(), "me-rong")
}

func Test_Partial_Helper_Good(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("partialFeeder", func(string) (string, error) {
		return `<div class="test">Plush!</div>`, nil
	})

	html, err := plush.PartialHelper(name, data, help)
	r.NoError(err)
	r.Equal(`<div class="test">Plush!</div>`, string(html))
}

func Test_Partial_Helper_With_Data(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{"name": "Yonghwan"}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("partialFeeder", func(string) (string, error) {
		return `<div class="test">Hello <%= name %></div>`, nil
	})

	html, err := plush.PartialHelper(name, data, help)
	r.NoError(err)
	r.Equal(`<div class="test">Hello Yonghwan</div>`, string(html))
}

func Test_Partial_Helper_With_Internal_Change(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContextWith(map[string]any{
		"number": 3,
	})}
	help.Set("partialFeeder", func(string) (string, error) {
		return `<% let number = number - 1
		%><div class="test">Hello <%= number %></div>`, nil
	})

	html, err := plush.PartialHelper(name, data, help)
	r.NoError(err)
	r.Equal(`<div class="test">Hello 2</div>`, string(html))
	r.Equal(3, help.Value("number"))
}

func Test_Partial_Helper_With_Recursion(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContextWith(map[string]any{
		"number": 3,
	})}
	help.Set("partialFeeder", func(string) (string, error) {
		return `<%=
		if (number > 0) { %><%
			let number = number - 1 %><%=
			partial("index") %><%= number %>, <%
		} %>`, nil
	})

	html, err := plush.PartialHelper(name, data, help)
	r.NoError(err)
	r.Equal(`0, 1, 2, `, string(html))
	r.Equal(3, help.Value("number"))
}

func Test_Partial_Helper_Render_Error(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("partialFeeder", func(string) (string, error) {
		return `<div class="test">Hello <%= name </div>`, nil
	})

	_, err := plush.PartialHelper(name, data, help)
	r.Error(err)
}

func Test_Partial_Helper_With_Layout(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{
		"name":   "Yonghwan",
		"layout": "container",
	}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("partialFeeder", func(name string) (string, error) {
		if name == "container" {
			return `<html><%= yield %></html>`, nil
		}
		return `<div class="test">Hello <%= name %></div>`, nil
	})

	html, err := plush.PartialHelper(name, data, help)
	r.NoError(err)
	r.Equal(`<html><div class="test">Hello Yonghwan</div></html>`, string(html))
}

func Test_Partial_Helper_Java_Script(t *testing.T) {
	r := require.New(t)

	name := "index.js"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("contentType", "application/javascript")
	help.Set("partialFeeder", func(string) (string, error) {
		return `alert('\'Hello\'');`, nil
	})

	html, err := plush.PartialHelper(name, data, help)
	r.NoError(err)
	r.Equal(`alert('\'Hello\'');`, string(html))
}

func Test_Partial_Helper_Java_Script_Without_Extension(t *testing.T) {
	r := require.New(t)

	name := "index"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("contentType", "application/javascript")
	help.Set("partialFeeder", func(string) (string, error) {
		return `alert('\'Hello\'');`, nil
	})

	html, err := plush.PartialHelper(name, data, help)
	r.NoError(err)
	r.Equal(`alert('\'Hello\'');`, string(html))
}

func Test_Partial_Helper_Javascript_With_HTML(t *testing.T) {
	r := require.New(t)

	name := "index.html"
	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("contentType", "application/javascript")
	help.Set("partialFeeder", func(string) (string, error) {
		return `alert('\'Hello\'');`, nil
	})

	html, err := plush.PartialHelper(name, data, help)
	r.NoError(err)
	r.Equal(`alert(\'\\\'Hello\\\'\');`, string(html))
}

func Test_Partial_Helper_Javascript_With_HTML_Partial(t *testing.T) {
	// https://github.com/gobuffalo/plush/issues/106
	r := require.New(t)

	data := map[string]any{}
	help := plush.HelperContext{Context: plush.NewContext()}
	help.Set("partialFeeder", func(name string) (string, error) {
		switch name {
		case "js_having_html_partial.js":
			return `alert('<%= partial("t1.html") %>');`, nil
		case "js_having_js_partial.js":
			return `alert('<%= partial("t1.js") %>');`, nil
		case "t1.html":
			return `<div><%= partial("p1.html") %></div>`, nil
		case "t1.js":
			return `<div><%= partial("p1.js") %></div>`, nil
		case "p1.html", "p1.js":
			return `<span>FORM</span>`, nil
		default:
			return "error", nil
		}
	})

	// without content-type, js escaping is not applied
	html, err := plush.PartialHelper("js_having_html_partial.js", data, help)
	r.NoError(err)
	r.Equal(`alert('<div><span>FORM</span></div>');`, string(html))

	// with content-type (should be set to work properly)
	help.Set("contentType", "application/javascript")

	// and including partials with js extension
	html, err = plush.PartialHelper("js_having_js_partial.js", data, help)
	r.NoError(err)
	r.Equal(`alert('<div><span>FORM</span></div>');`, string(html))

	// has content-type but including html extension
	html, err = plush.PartialHelper("js_having_html_partial.js", data, help)
	r.NoError(err)
	r.Equal(`alert('\u003Cdiv\u003E\\u003Cspan\\u003EFORM\\u003C/span\\u003E\u003C/div\u003E');`, string(html))
}

func Test_Partial_Helper_No_Default_Helper_Override(t *testing.T) {
	r := require.New(t)

	t.Run("Existing key", func(t *testing.T) {
		help := plush.HelperContext{Context: plush.NewContextWith(map[string]any{
			"truncate": func(s string, opts hctx.Map) string {
				return s
			},
		})}

		help.Set("partialFeeder", func(string) (string, error) {
			return `<%= truncate("xxxxxxxxxxxaaaaaaaaaa", {size: 10}) %>`, nil
		})

		html, err := plush.PartialHelper("index", map[string]any{}, help)
		r.NoError(err)
		r.Equal(`xxxxxxxxxxxaaaaaaaaaa`, string(html))
	})

	t.Run("Unexisting", func(t *testing.T) {
		help := plush.HelperContext{Context: plush.NewContextWith(map[string]any{})}

		help.Set("partialFeeder", func(string) (string, error) {
			return `<%= truncate("xxxxxxxxxxxaaaaaaaaaa", {size: 10}) %>`, nil
		})

		html, err := plush.PartialHelper("index", map[string]any{}, help)
		r.NoError(err)
		r.Equal(`xxxxxxx...`, string(html))
	})

}
