package colorful

import (
	"encoding/json"
	"reflect"
	"testing"
)

type CompositeType struct {
	Name  string   `json:"name,omitempty"`
	Color HexColor `json:"color,omitempty"`
}

func TestHexColorCompositeJson(t *testing.T) {
	var obj = CompositeType{Name: "John", Color: HexColor{R: 1, G: 0, B: 1}}
	var jsonData, err = json.Marshal(obj)
	if err != nil {
		t.Errorf("json.Marshall(obj) wrote %v", err)
	}
	var obj2 CompositeType
	err = json.Unmarshal(jsonData, &obj2)

	if err != nil {
		t.Errorf("json.Unmarshall(%s) wrote %v", jsonData, err)
	}

	if !reflect.DeepEqual(obj2, obj) {
		t.Errorf("json.Unmarshal(json.Marsrhall(obj)) != obj")
	}

}

// TestHexColorString covers String on every target, including the ones where
// the database/sql methods are built out.
func TestHexColorString(t *testing.T) {
	for _, tc := range []struct {
		hc HexColor
		s  string
	}{
		{HexColor{R: 0, G: 0, B: 0}, "#000000"},
		{HexColor{R: 1, G: 0, B: 1}, "#ff00ff"},
		{HexColor{R: 1, G: 1, B: 1}, "#ffffff"},
	} {
		if got := tc.hc.String(); got != tc.s {
			t.Errorf("_.String() == %v, want %v", got, tc.s)
		}
	}
}

func TestHexColorUnmarshalJSONNull(t *testing.T) {
	// A JSON null leaves a non-pointer field alone in encoding/json, so a
	// struct with a HexColor field must decode {"color":null} instead of
	// failing on the empty string a null unmarshals into.
	obj := CompositeType{Name: "John", Color: HexColor{R: 1, G: 0, B: 1}}
	if err := json.Unmarshal([]byte(`{"name":"Jane","color":null}`), &obj); err != nil {
		t.Fatalf("json.Unmarshal with null color: %v", err)
	}
	if obj.Name != "Jane" {
		t.Errorf("name = %q, want Jane", obj.Name)
	}
	if want := (HexColor{R: 1, G: 0, B: 1}); obj.Color != want {
		t.Errorf("color = %v, want unchanged %v", obj.Color, want)
	}
}

func TestHexColorUnmarshalYAMLNull(t *testing.T) {
	hc := HexColor{R: 1, G: 0, B: 1}
	// A YAML null unmarshals into a nil *string.
	null := func(v interface{}) error {
		*v.(**string) = nil
		return nil
	}
	if err := hc.UnmarshalYAML(null); err != nil {
		t.Fatalf("UnmarshalYAML(null): %v", err)
	}
	if want := (HexColor{R: 1, G: 0, B: 1}); hc != want {
		t.Errorf("color = %v, want unchanged %v", hc, want)
	}
	// An empty string is still not a hex color.
	empty := func(v interface{}) error {
		s := ""
		*v.(**string) = &s
		return nil
	}
	if err := hc.UnmarshalYAML(empty); err == nil {
		t.Error("UnmarshalYAML(\"\"): expected an error, got nil")
	}
}
