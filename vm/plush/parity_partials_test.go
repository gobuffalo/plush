package plush_test

import (
	"encoding/json"
	"fmt"
	"html/template"
	"strings"
	"testing"

	rootplush "github.com/gobuffalo/plush/v5"
	"github.com/gobuffalo/plush/v5/helpers/hctx"
	"github.com/gobuffalo/plush/v5/helpers/meta"
	"github.com/gobuffalo/plush/v5/templatecache/inmemory"
	vmplush "github.com/gobuffalo/plush/v5/vm/plush"
	"github.com/stretchr/testify/require"
)

type parityPartialNode struct {
	Label    string
	Enabled  bool
	Children []parityPartialNode
}

type parityPartialRecordSet struct {
	PathPrefix string
	Records    []parityPartialRecord
}

type parityPartialRecord struct {
	Slug string
}

type parityPartialViewEnvelope struct {
	RecordSet *parityPartialRecordSet
}

type parityPartialRootView struct {
	PathPrefix string
}

func Test_Parity_Partials_Simple(t *testing.T) {
	compareRender(t, `<%= partial("hello.plush") %>`, contextWith(map[string]interface{}{
		"partialFeeder": func(name string) (string, error) {
			return `<p>Hello</p>`, nil
		},
	}))
}

func Test_Parity_Phase_12_Nested_Partial_Path_Metadata(t *testing.T) {
	gg := meta.TemplateFileKey
	partials := map[string]string{
		"partials/code-1.plush.html": `<%= partial("testing/code-2.plush.html") %>`,
		"testing/code-2.plush.html":  `<%= partial("testing/code-3.plush.html") %>`,
		"testing/code-3.plush.html":  `CODE3 PRINT <%= ` + gg + ` %>`,
	}

	compareRender(t, `<%= partial("partials/code-1.plush.html") %>`, func() hctx.Context {
		ctx := rootplush.NewContext()
		ctx.Set("partialFeeder", func(name string) (string, error) {
			return partials[name], nil
		})
		ctx.Set(meta.TemplateBaseFileNameKey, "path/record_listing")
		ctx.Set(meta.TemplateFileKey, "/fake/templates/path/record_listing.html")
		ctx.Set(meta.TemplateExtensionKey, "html")
		return ctx
	})
}

func Test_Parity_Partials_Three_Level_Chain_Inherits_Shadowed_Local(t *testing.T) {
	cache := inmemory.NewMemoryCache()
	rootplush.PlushCacheSetup(cache)
	defer rootplush.ClearTemplateCache()

	partials := map[string]string{
		"level-one.plush.html": `<%= partial("nested/level-two.plush.html") %>`,
		"nested/level-two.plush.html": `<% let view_state = get_view_state() %>` +
			`<%= if (view_state && view_state.RecordSet.Records) { %>` +
			`<%= partial("nested/level-three.plush.html") %><% } %>`,
		"nested/level-three.plush.html": `<%= for (_, record) in view_state.RecordSet.Records { %>` +
			`<a href="/<%= view_state.RecordSet.PathPrefix %>/<%= record.Slug %>"><%= record.Slug %></a>` +
			`<% } %>`,
	}
	newContext := func() hctx.Context {
		ctx := rootplush.NewContextWith(map[string]interface{}{
			// The level-two local must shadow this differently shaped root value
			// throughout both nested partial calls.
			"view_state": parityPartialRootView{PathPrefix: "wrong-root"},
			"get_view_state": func() parityPartialViewEnvelope {
				return parityPartialViewEnvelope{RecordSet: &parityPartialRecordSet{
					PathPrefix: "local-path",
					Records: []parityPartialRecord{
						{Slug: "first-record"},
						{Slug: "second-record"},
					},
				}}
			},
			"partialFeeder": parityRecursivePartialFeeder(partials),
		})
		ctx.Set(meta.TemplateFileKey, "nested-partial-root.plush.html")
		return ctx
	}

	const input = `<%= partial("level-one.plush.html") %>`
	const expected = `<a href="/local-path/first-record">first-record</a>` +
		`<a href="/local-path/second-record">second-record</a>`
	interpreterOut, interpreterErr := rootplush.Render(input, newContext())
	require.NoError(t, interpreterErr)
	require.Equal(t, expected, interpreterOut)

	for range 2 {
		vmOut, vmErr := renderVMContext(t, input, newContext())
		require.NoError(t, vmErr)
		require.Equal(t, expected, vmOut)
	}
}

func Test_Parity_Partials_Three_Level_Compatibility_Fallback_Rejects_Invalid_Shadowed_Field(t *testing.T) {
	partials := map[string]string{
		"level-one.plush.html": `<%= partial("nested/level-two.plush.html") %>`,
		"nested/level-two.plush.html": `<% let view_state = get_view_state() %>` +
			`<%= partial("nested/level-three.plush.html") %>`,
		"nested/level-three.plush.html": `<%= compatibility({}) { %>` +
			`<%= view_state.PathPrefix %><% } %>`,
	}
	newContext := func() hctx.Context {
		return rootplush.NewContextWith(map[string]interface{}{
			"view_state": parityPartialRootView{PathPrefix: "wrong-root"},
			"get_view_state": func() parityPartialViewEnvelope {
				return parityPartialViewEnvelope{RecordSet: &parityPartialRecordSet{
					PathPrefix: "local-path",
				}}
			},
			"compatibility": func(_ map[string]interface{}, help rootplush.HelperContext) (template.HTML, error) {
				body, err := help.Block()
				return template.HTML(body), err
			},
			"partialFeeder": parityRecursivePartialFeeder(partials),
		})
	}

	const input = `<%= partial("level-one.plush.html") %>`
	_, interpreterErr := rootplush.RenderInterpreter(input, newContext())
	requireInvalidNestedViewFieldError(t, interpreterErr)

	previousFallback := rootplush.SetVMGenericFallback(true)
	defer rootplush.SetVMGenericFallback(previousFallback)
	vmCtx := newContext()
	rootplush.EnableRenderPartialFallbackDiagnostics(vmCtx)
	_, vmErr := vmplush.Render(input, vmCtx)
	requireInvalidNestedViewFieldError(t, vmErr)

	diagnostics, ok := rootplush.RenderDiagnosticsFromContext(vmCtx)
	require.True(t, ok)
	require.Equal(t, 1, diagnostics.PartialFallbacks.Calls)
	require.Len(t, diagnostics.PartialFallbacks.Details, 1)
	require.Equal(t, rootplush.RenderPartialFallbackBlockCallCompatibility, diagnostics.PartialFallbacks.Details[0].Reason)
	require.Equal(t, 1, diagnostics.PartialFallbacks.Details[0].Calls)
	require.Contains(t, diagnostics.PartialFallbacks.Details[0].Name, "nested/level-three.plush.html")
}

func requireInvalidNestedViewFieldError(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	require.ErrorContains(t, err, "'view_state' does not have a field or method named 'PathPrefix'")
	require.ErrorContains(t, err, "view_state.PathPrefix")
}

func Test_Parity_Phase_12_Partials_Data_Recursion_Layout_And_Yield(t *testing.T) {
	compareRender(t, `<%= partial("card", {name: "Mido", layout: "shell"}) %>`, contextWith(map[string]interface{}{
		"partialFeeder": func(name string) (string, error) {
			if name == "shell" {
				return `<main><%= yield %></main>`, nil
			}
			return `<p>Hello <%= name %></p>`, nil
		},
	}))

	compareRender(t, `<%= partial("count") %><%= number %>`, contextWith(map[string]interface{}{
		"number": 3,
		"partialFeeder": func(string) (string, error) {
			return `<%= if (number > 0) { %><% let number = number - 1 %><%= partial("count") %><%= number %>, <% } %>`, nil
		},
	}))
}

func Test_Parity_Partials_Four_Level_Recursive_Loops_Update_Main_Array(t *testing.T) {
	partialSource := `<%= for (_, node) in nodes { %>` +
		`<%= if (node.Enabled) { %>` +
		`<% let entry = "enter:" + node.Label %>` +
		`<% collected = collected + entry %>` +
		`<%= if (len(node.Children) > 0) { %>` +
		`<%= partial("tree.plush.html", {nodes: node.Children}) %>` +
		`<% } %>` +
		`<% let exit = "exit:" + node.Label %>` +
		`<% collected = collected + exit %>` +
		`<% } %>` +
		`<% } %>`

	input := `<% let collected = [] %><%= partial("tree.plush.html", {nodes: nodes}) %><%= json_encode(collected) %>`
	expected := `["enter:root","enter:branch","enter:leaf","enter:tip","exit:tip","exit:leaf","exit:branch","enter:sibling","exit:sibling","exit:root"]`

	comparePlannedRender(t, input, contextWith(map[string]interface{}{
		"nodes": []parityPartialNode{
			{
				Label:   "root",
				Enabled: true,
				Children: []parityPartialNode{
					{
						Label:   "branch",
						Enabled: true,
						Children: []parityPartialNode{
							{
								Label:   "leaf",
								Enabled: true,
								Children: []parityPartialNode{
									{Label: "tip", Enabled: true},
								},
							},
							{
								Label:   "disabled",
								Enabled: false,
								Children: []parityPartialNode{
									{Label: "never-rendered", Enabled: true},
								},
							},
						},
					},
					{Label: "sibling", Enabled: true},
				},
			},
			{Label: "disabled-root", Enabled: false},
		},
		"json_encode": func(value interface{}) template.HTML {
			encoded, _ := json.Marshal(value)
			return template.HTML(encoded)
		},
		"partialFeeder": func(name string) (string, error) {
			if name != "tree.plush.html" {
				return "", fmt.Errorf("unexpected partial %q", name)
			}
			return partialSource, nil
		},
	}), expected)
}

func Test_Parity_Partials_Data_Map_Values(t *testing.T) {
	compareRender(t, `<%= partial("row", {name: first, title: robot.Name}) %>|<%= partial("row", {name: second, title: "literal"}) %>|<%= name %>`, contextWith(map[string]interface{}{
		"name":   "Outer",
		"first":  "Mido",
		"second": "Fry",
		"robot": struct {
			Name string
		}{Name: "Bender"},
		"partialFeeder": func(string) (string, error) {
			return `<span><%= name %>:<%= title %></span>`, nil
		},
	}))
}

func Test_Parity_Partials_Data_Map_Helper_Call_Value(t *testing.T) {
	compareRender(t, `<%= partial("row", {label: label(record.Name, prefix)}) %>|<%= record.Name %>`, contextWith(map[string]interface{}{
		"record": struct {
			Name string
		}{Name: "<Bender>"},
		"prefix": "robot",
		"label": func(name string, prefix string) string {
			return prefix + ":" + name
		},
		"partialFeeder": func(string) (string, error) {
			return `<span><%= label %></span>`, nil
		},
	}))
}

func Test_Parity_Partial_Assigns_Parent_Binding(t *testing.T) {
	compareRender(t, `<%= if (currentRoute.PathName == "target") { %><% let lookup = {} %><%= partial("partials/lookup-file.html") %><%= lookup["primary"] %><% } %>`, contextWith(map[string]interface{}{
		"currentRoute": struct {
			PathName string
		}{PathName: "target"},
		"partialFeeder": func(name string) (string, error) {
			require.Equal(t, "partials/lookup-file.html", name)
			return `<% lookup = {"primary": "current-id"} %>`, nil
		},
	}))
}

func Test_Parity_Phase_12_Partial_Java_Script_Escaping(t *testing.T) {
	compareRender(t, `<%= partial("index.html") %>|<%= partial("index.js") %>|<%= partial("index") %>`, contextWith(map[string]interface{}{
		"contentType": "application/javascript",
		"partialFeeder": func(string) (string, error) {
			return `alert('\'Hello\'');`, nil
		},
	}))

	compareRender(t, `<%= partial("js_having_html_partial.js") %>|<%= partial("js_having_js_partial.js") %>`, contextWith(map[string]interface{}{
		"contentType": "application/javascript",
		"partialFeeder": func(name string) (string, error) {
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
				return "", fmt.Errorf("unknown partial %s", name)
			}
		},
	}))
}

func Test_Parity_Phase_12_Partial_No_Default_Helper_Override(t *testing.T) {
	compareRender(t, `<%= partial("index") %>`, contextWith(map[string]interface{}{
		"truncate": func(s string, opts hctx.Map) string {
			return s
		},
		"partialFeeder": func(string) (string, error) {
			return `<%= truncate("xxxxxxxxxxxaaaaaaaaaa", {size: 10}) %>`, nil
		},
	}))
}

func Test_Parity_Phase_12_Partial_Feeder_Errors(t *testing.T) {
	compareBothRenderError(t, `<%= partial("missing") %>`, contextWith(map[string]interface{}{
		"partialFeeder": func(name string) (string, error) {
			return "", fmt.Errorf("missing %s", name)
		},
	}))

	compareBothRenderError(t, `<%= partial("bad") %>`, contextWith(map[string]interface{}{
		"partialFeeder": func(string) (string, error) {
			return `<%= missing </div>`, nil
		},
	}))
}

func Test_Phase_12_VM_Plush_Cache_Hole_Skeleton_For_Plush_Filenames(t *testing.T) {
	for _, filename := range []string{"phase12.plush", "phase12.plush.html"} {
		t.Run(filename, func(t *testing.T) {
			cache := inmemory.NewMemoryCache()
			rootplush.PlushCacheSetup(cache)
			defer rootplush.ClearTemplateCache()

			ctx := rootplush.NewContextWith(map[string]interface{}{
				"items":  []string{"a", "b"},
				"suffix": "1",
			})
			ctx.Set(meta.TemplateFileKey, filename)

			input := `<%= items[0] %><%H suffix %><%= items[1] %>`
			out, err := renderVMContext(t, input, ctx)
			require.NoError(t, err)
			require.Equal(t, "a1b", out)
			requireCacheKey(t, cache, rootplush.GenerateASTKey(filename))
			requireCacheKey(t, cache, "full:"+filename)

			ctx.Set("suffix", "2")
			out, err = renderVMContext(t, input, ctx)
			require.NoError(t, err)
			require.Equal(t, "a2b", out)
		})
	}
}

func Test_Phase_12_VM_Plush_Non_Plush_Filename_Does_Not_Use_Hole_Cache(t *testing.T) {
	cache := inmemory.NewMemoryCache()
	rootplush.PlushCacheSetup(cache)
	defer rootplush.ClearTemplateCache()

	ctx := rootplush.NewContext()
	ctx.Set(meta.TemplateFileKey, "phase12.txt")

	out, err := renderVMContext(t, `<%= "a" %><%H "hole" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "a<PLUSH_HOLE_0>", out)

	out, err = renderVMContext(t, `<%= "b" %><%H "hole" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "b<PLUSH_HOLE_0>", out)
}

func Test_VM_Bytecode_Caches_HTML_Template_Filenames(t *testing.T) {
	cache := inmemory.NewMemoryCache()
	rootplush.PlushCacheSetup(cache)
	defer rootplush.ClearTemplateCache()

	filename := "bytecode-cache.html"
	require.False(t, rootplush.IsPlushTemplateFile(filename))
	require.True(t, rootplush.IsVMBytecodeCacheableTemplateFile(filename))

	ctx := rootplush.NewContext()
	ctx.Set(meta.TemplateFileKey, filename)

	out, err := renderVMContext(t, `<%= "old" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "old", out)
	requireCacheKey(t, cache, rootplush.GenerateASTKey(filename))

	out, err = renderVMContext(t, `<%= "new" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "new", out)
}

func Test_Phase_12_VM_Plush_Cache_Uses_Current_URL_In_Full_Key(t *testing.T) {
	cache := inmemory.NewMemoryCache()
	rootplush.PlushCacheSetup(cache)
	defer rootplush.ClearTemplateCache()

	ctx := rootplush.NewContext()
	ctx.Set(meta.TemplateFileKey, "phase12-url.plush")
	ctx.Set(meta.TemplateCurrentUrlKey, "/records/123?ignored=true")

	out, err := renderVMContext(t, `<%= "x" %><%H "hole" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "xhole", out)
	requireCacheKey(t, cache, "full:phase12-url.plush|url:records_123")
}

func Test_Phase_12_VM_Plush_Caches_Bytecode_By_AST_Key(t *testing.T) {
	cache := inmemory.NewMemoryCache()
	rootplush.PlushCacheSetup(cache)
	defer rootplush.ClearTemplateCache()

	filename := "phase12-bytecode.plush"
	ctx := rootplush.NewContext()
	ctx.Set(meta.TemplateFileKey, filename)

	out, err := renderVMContext(t, `<%= "old" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "old", out)
	requireCacheKey(t, cache, rootplush.GenerateASTKey(filename))

	out, err = renderVMContext(t, `<%= "new" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "new", out)

	cache.Delete(rootplush.GenerateASTKey(filename))
	out, err = renderVMContext(t, `<%= "new" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "new", out)
}

func Test_Phase_12_VM_Plush_Caches_Bytecode_Without_AST_Or_Source(t *testing.T) {
	cache := inmemory.NewMemoryCache()
	rootplush.PlushCacheSetup(cache)
	defer rootplush.ClearTemplateCache()

	filename := "phase12-bytecode-only.plush"
	ctx := rootplush.NewContext()
	ctx.Set(meta.TemplateFileKey, filename)

	out, err := renderVMContext(t, `<%= "old" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "old", out)

	key := rootplush.GenerateASTKey(filename)
	entry, ok := cache.Get(key)
	require.True(t, ok)
	require.NotNil(t, entry.VMBytecode)
	require.Nil(t, entry.Program)
	require.Empty(t, entry.Input)

	out, err = renderVMContext(t, `<%= "new" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "new", out)
	entry, ok = cache.Get(key)
	require.True(t, ok)
	require.Nil(t, entry.Program)

	out, err = rootplush.Render(`<%= "new" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "new", out)
	entry, ok = cache.Get(key)
	require.True(t, ok)
	require.NotNil(t, entry.Program)
	require.NotNil(t, entry.VMBytecode)
	require.Empty(t, entry.Input)
}

func Test_Phase_12_VM_Plush_Uses_Existing_Interpreter_AST_Cache(t *testing.T) {
	cache := inmemory.NewMemoryCache()
	rootplush.PlushCacheSetup(cache)
	defer rootplush.ClearTemplateCache()

	filename := "phase12-interpreter-ast.plush"
	ctx := rootplush.NewContext()
	ctx.Set(meta.TemplateFileKey, filename)

	out, err := rootplush.Render(`<%= "ast" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "ast", out)

	key := rootplush.GenerateASTKey(filename)
	entry, ok := cache.Get(key)
	require.True(t, ok)
	require.NotNil(t, entry.Program)
	require.Nil(t, entry.VMBytecode)
	require.Empty(t, entry.Input)

	out, err = renderVMContext(t, `<%= "new" %>`, ctx)
	require.NoError(t, err)
	require.Equal(t, "new", out)

	entry, ok = cache.Get(key)
	require.True(t, ok)
	require.Nil(t, entry.Program)
	require.NotNil(t, entry.VMBytecode)
	require.Empty(t, entry.Input)
}

func requireCacheKey(t *testing.T, cache *inmemory.MemoryCache, key string) {
	t.Helper()
	_, ok := cache.Get(key)
	require.True(t, ok, "expected cache key %q", key)
}

func Test_Parity_Phase_12_Metadata_Normalization(t *testing.T) {
	compareRender(t, `<%= partial("child.plush.html") %>`, contextWith(map[string]interface{}{
		"partialFeeder": func(name string) (string, error) {
			require.True(t, strings.HasSuffix(name, ".plush.html"))
			return `<%= filename() %>`, nil
		},
	}))
}

func Test_Parity_Phase_12_Partial_Safe_Yield_HTML(t *testing.T) {
	compareRender(t, `<%= partial("body", {layout: "layout"}) %>`, contextWith(map[string]interface{}{
		"partialFeeder": func(name string) (string, error) {
			if name == "layout" {
				return `<section><%= yield %></section>`, nil
			}
			return string(template.HTML(`<strong>safe</strong>`)), nil
		},
	}))
}
