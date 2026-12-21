package profile

import (
	"reflect"
	"testing"
)

func FuzzParse(f *testing.F) {
	f.Add([]byte(`{"version":1,"flavor":"mocha","tools":{"eza":true},"enabled_shells":["bash"]}`))
	f.Add([]byte(`{"version":2}`))
	f.Add([]byte(`{"version":`))

	f.Fuzz(func(t *testing.T, data []byte) {
		profile, err := Parse(data)
		if err != nil {
			return
		}
		if profile == nil {
			t.Fatal("Parse returned a nil profile without an error")
		}
		if profile.Version != 1 {
			t.Fatalf("Parse returned unsupported version %d", profile.Version)
		}

		marshaled, err := profile.Marshal()
		if err != nil {
			t.Fatalf("Marshal failed: %v", err)
		}
		roundTripped, err := Parse(marshaled)
		if err != nil {
			t.Fatalf("Parse of marshaled profile failed: %v", err)
		}
		if !reflect.DeepEqual(profile, roundTripped) {
			t.Fatalf("profile changed after round-trip:\n got: %#v\nwant: %#v", roundTripped, profile)
		}
	})
}
