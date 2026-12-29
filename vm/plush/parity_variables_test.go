package plush_test

import "testing"

type parityCategory struct {
	Records []parityRecord
}

type parityRecord struct {
	Name []string
}

type parityRecordWithFields struct {
	Fields map[string]string
}

func Test_Parity_Variables_Let_And_Assign(t *testing.T) {
	compareRender(t, `<% let message = "hello" %><% message = "bye" %><%= message %>`, emptyContext)
}

func Test_Parity_Variables_Let_And_Assign_In_Same_Script_Block(t *testing.T) {
	compareRender(t, `<% let value = "fallback"; value = record.Fields["shade"]; %><%= value %>`, contextWith(map[string]any{
		"record": parityRecordWithFields{
			Fields: map[string]string{
				"shade": "blue",
			},
		},
	}))
}

func Test_Parity_Variables_Let_And_Assign_In_Partial_Script_Block(t *testing.T) {
	compareRender(t, `<%= partial("details.plush.html") %>`, contextWith(map[string]any{
		"record": parityRecordWithFields{
			Fields: map[string]string{
				"shade": "blue",
			},
		},
		"partialFeeder": func(name string) (string, error) {
			return `<% let value = "fallback"; value = record.Fields["shade"]; %><%= value %>`, nil
		},
	}))
}

func Test_Parity_Variables_Partial_Assignment_To_Missing_Map_Value(t *testing.T) {
	compareRender(t, `<%= partial("details.plush.html", {record: record}) %>`, contextWith(map[string]any{
		"record": parityRecordWithFields{
			Fields: map[string]string{},
		},
		"partialFeeder": func(name string) (string, error) {
			return `<% let value = "fallback"; value = record.Fields["missing"]; %><%= value %>`, nil
		},
	}))
}

func Test_Parity_Variables_Fast_Local_Let_Helper_Call(t *testing.T) {
	compareRender(t, `<% let message = greet(name) %><%= wrap(message) %>|<%= message %>`, contextWith(map[string]any{
		"name":    "Mido",
		"message": "outer",
		"greet": func(name string) string {
			return "hi " + name
		},
		"wrap": func(value string) string {
			return "[" + value + "]"
		},
	}))
}

func Test_Parity_Variables_Unknown_Assignment_Errors(t *testing.T) {
	compareBothRenderError(t, `<% foo = "baz" %>`, emptyContext)
}

func Test_Parity_Variables_Identifiers_With_Digits(t *testing.T) {
	compareRender(t, `<%= my123greet %> <%= name3 %>`, contextWith(map[string]any{
		"my123greet": "hi",
		"name3":      "mark",
	}))
}

func Test_Parity_Variables_Identifier_Ending_In_Number_Loop(t *testing.T) {
	compareRender(t, `<%= for (n) in myvar1 { return n } %>`, contextWith(map[string]any{
		"myvar1": []string{"john", "paul"},
	}))
}

func Test_Parity_Variables_Array_And_Hash_Index(t *testing.T) {
	compareRender(t, `<% let h = {"name": "mark"} %><% let a = ["m", "e"] %><%= h["name"] %><%= a[1] %>`, emptyContext)
}

func Test_Parity_Variables_Hash_Index_Assignment_And_Missing_Key(t *testing.T) {
	compareRender(t, `<p><% let h = {"a": "A"} %><% h["a"] = "C" %><%= h["a"] %>:<%= h["missing"] %></p>`, emptyContext)
}

func Test_Parity_Variables_Array_Index_Assignment(t *testing.T) {
	compareRender(t, `<p><% let a = [1, 2, "three"] %><% a[0] = 3 %><%= a[0] %></p>`, emptyContext)
}

func Test_Parity_Variables_Array_Append(t *testing.T) {
	compareRender(t, `<% let a = [1, "two"] %><% a = a + 3 %><%= a %>`, emptyContext)
}

func Test_Parity_Variables_Native_Slice_Index_Assignment(t *testing.T) {
	type item struct {
		Name string
	}

	compareBothRenderError(t, `<% let a = myArray %><% a[0] = "HELLO WORLD" %>`, contextWith(map[string]any{
		"myArray": []item{{Name: "t"}},
	}))
}

func Test_Parity_Variables_Native_Interface_Slice_Assignment(t *testing.T) {
	type item struct {
		Name string
	}

	compareRender(t, `<% let a = myArray %><% a[0] = "HELLO WORLD" %><%= a %>`, contextWith(map[string]any{
		"myArray": []any{item{Name: "t"}, item{Name: "g"}},
	}))
}

func Test_Parity_Variables_Native_Slice_Append_Success(t *testing.T) {
	compareRender(t, `<% let a = myArray %><% a = a + 1 %><%= a %>`, contextWith(map[string]any{
		"myArray": []any{"a", "b"},
	}))
	compareRender(t, `<% let a = myInts %><% a = a + 3 %><%= a[2] %>`, contextWith(map[string]any{
		"myInts": []int{1, 2},
	}))
	compareRender(t, `<% let a = myStrings %><% a = a + "c" %><%= a[2] %>`, contextWith(map[string]any{
		"myStrings": []string{"a", "b"},
	}))
}

func Test_Parity_Variables_Native_Typed_Slice_Append_Error(t *testing.T) {
	compareBothRenderError(t, `<% let a = myArray %><% a = a + 1 %><%= a %>`, contextWith(map[string]any{
		"myArray": []string{"a", "b"},
	}))
}

func Test_Parity_Variables_Access_Callee_Array(t *testing.T) {
	compareRender(t, `<% let a = record_listing.Records[0].Name[0] %><%= a %>`, contextWith(map[string]any{
		"record_listing": parityCategory{
			Records: []parityRecord{
				{Name: []string{"Buffalo"}},
			},
		},
	}))
}

func Test_Parity_Variables_Access_Callee_Array_Out_Of_Bounds(t *testing.T) {
	compareBothRenderError(t, `<% let a = record_listing.Records[0].Name[0] %><%= a %>`, contextWith(map[string]any{
		"record_listing": parityCategory{},
	}))
}
