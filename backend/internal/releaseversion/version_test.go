package releaseversion

import "testing"

func TestReleaseVersion(t *testing.T) {
	for _, v := range []string{"", "v0.2.32", "0.2.32-rc.2", "0.2.32-rd.0", "0.2.32-rd.1/next", "0.2.32-rd.0001", "0.2.032-rd.1"} {
		if Valid(v) {
			t.Errorf("accepted %q", v)
		}
	}
	ordered := []string{"0.2.32", "0.2.32-rd.1", "0.2.32-rd.9", "0.2.32-rd.10", "0.2.33-rd.1", "0.10.0-rd.1"}
	for i, v := range ordered {
		if !Valid(v) || Compare(v, v) != 0 {
			t.Errorf("invalid %q", v)
		}
		for _, w := range ordered[i+1:] {
			if Compare(v, w) >= 0 || Compare(w, v) <= 0 {
				t.Errorf("bad ordering %s and %s", v, w)
			}
		}
	}
}
