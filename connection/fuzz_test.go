package connection

import (
	"bytes"
	"testing"
)

// FuzzParse: any connection file is read without a panic, and encrypting the password changes only the password: after it
// the file says the same, and the key gives back the password from before the change.
//
// REQ: SAFE-003
func FuzzParse(f *testing.F) {
	f.Add([]byte("[connection]\nhost = 127.0.0.1\nport = 3306\nuser = shop\npass = secret\nbase = shop\n"))
	f.Add([]byte("; note\r\n[connection]\r\nengine=mysql\r\npass = a = b \r\n"))
	f.Add([]byte("[connection]\npass = sealed:1:AAAA\nbase=x\n[other]\nx"))
	key := bytes.Repeat([]byte{7}, KeySize)
	f.Fuzz(func(t *testing.T, src []byte) {
		cfg, errs := Parse(src)
		for _, e := range errs {
			if e.Line < 1 || e.Msg == "" {
				t.Fatalf("incomplete error %+v", e)
			}
		}
		out, changed, err := Seal(src, key, bytes.NewReader(make([]byte, 64)))
		if err != nil {
			t.Fatal(err)
		}
		if !changed && !bytes.Equal(out, src) {
			t.Fatal("the file changed")
		}
		if len(errs) > 0 {
			return
		}
		after, errs := Parse(out)
		if len(errs) > 0 {
			t.Fatalf("after sealing: %v\n%s", errs[0], out)
		}
		if changed {
			pass, err := after.Reveal(key)
			if err != nil || pass != cfg.Pass || !after.Sealed() {
				t.Fatalf("password %q, want %q (%v)", pass, cfg.Pass, err)
			}
			after.Pass = cfg.Pass
		}
		if *after != *cfg {
			t.Fatalf("%+v, want %+v", after, cfg)
		}
	})
}
