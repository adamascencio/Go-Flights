package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestJSONInputErrors(t *testing.T) {
	for input, field := range map[string]string{
		`{"frm":"LAX"}`: "frm", `{"adults":"2"}`: "adults", `{"airlines":"AA"}`: "airlines", `{}` + " {}": "json_input", `[`: "json_input", `{}`: "from",
	} {
		var out, stderr bytes.Buffer
		code := Run([]string{"-json-input"}, strings.NewReader(input), &out, &stderr)
		var got struct{ Error Error }
		if code != 2 || stderr.Len() != 0 || json.Unmarshal(out.Bytes(), &got) != nil || got.Error.Field != field || got.Error.Code != "invalid_argument" {
			t.Errorf("%s: %d %s %s", input, code, out.String(), stderr.String())
		}
	}
}

func TestEquivalentInput(t *testing.T) {
	args := strings.Fields("-output json -from LAX -to MEX -date " + day(1) + " -max-stops 0 -return " + day(7) + " -sort price -limit 1")
	want, opts, err := Parse(args, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"from":"lax","to":"mex","date":"` + day(1) + `","return_date":"` + day(7) + `","max_stops":0,"sort":["price"],"limit":1}`
	got, o, err := parse([]string{"-json-input"}, strings.NewReader(body), io.Discard)
	if err != nil || o != opts || !reflect.DeepEqual(got, want) {
		t.Fatal(got, o, err)
	}
}
