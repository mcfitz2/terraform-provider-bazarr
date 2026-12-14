package provider

import (
	"encoding/json"
	"net/url"
	"reflect"
	"testing"
)

func TestFormKey(t *testing.T) {
	f := field{Setting: "general.path_mappings_movie"}
	if got := f.formKey(); got != "settings-general-path_mappings_movie" {
		t.Fatalf("formKey = %q", got)
	}
}

func TestSetList(t *testing.T) {
	form := url.Values{}
	setList(form, "k", nil)
	if !reflect.DeepEqual(form["k"], []string{""}) {
		t.Fatalf("empty list must be sent as one empty value, got %#v", form["k"])
	}
	setList(form, "k", []string{"/tv,/media/tv", "/a,/b"})
	if !reflect.DeepEqual(form["k"], []string{"/tv,/media/tv", "/a,/b"}) {
		t.Fatalf("got %#v", form["k"])
	}
}

func TestToInt64(t *testing.T) {
	for _, v := range []any{json.Number("42"), float64(42), "42"} {
		n, err := toInt64(v)
		if err != nil || n != 42 {
			t.Fatalf("toInt64(%#v) = %d, %v", v, n, err)
		}
	}
	if _, err := toInt64(true); err == nil {
		t.Fatal("toInt64(bool) should fail")
	}
}
