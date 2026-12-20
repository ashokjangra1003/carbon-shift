package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestSavings(t *testing.T) {
	cases := []struct{ name, input, expected string }{
		{"deferring a batch", `{"before":[8,2],"after":[2,8],"intensity":[600,100]}`, `3000`},
		{"a worse schedule", `{"before":[1,0],"after":[0,1],"intensity":[10,20]}`, `-10`},
		{"unequal workloads", `{"before":[1],"after":[2],"intensity":[100]}`, ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			err := run(strings.NewReader(test.input), &out)
			if test.expected == "" {
				if err == nil || out.Len() != 0 {
					t.Fatalf("expected rejection, got %q and %v", out.String(), err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(test.expected), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %s, want %s", out.String(), test.expected)
			}
		})
	}
}

func TestInputBoundary(t *testing.T) {
	for _, bad := range []string{"{", "null", "[]", `{"unexpected":true}`, "{} {}"} {
		if err := run(strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
