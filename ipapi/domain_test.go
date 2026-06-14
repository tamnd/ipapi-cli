package ipapi

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the URI driver's pure string functions
// and the host wiring (resolve), which need no network. The client's
// HTTP behaviour is covered in ipapi_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "ipapi" {
		t.Errorf("Scheme = %q, want ipapi", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "ipapi" {
		t.Errorf("Identity.Binary = %q, want ipapi", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct{ in, typ, id string }{
		{"1.1.1.1", "ip", "1.1.1.1"},
		{"8.8.8.8", "ip", "8.8.8.8"},
		{"2001:db8::1", "ip", "2001:db8::1"},
		{"self", "ip", "self"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ || id != tc.id {
			t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
				tc.in, typ, id, err, tc.typ, tc.id)
		}
	}
}

func TestClassifyEmpty(t *testing.T) {
	_, _, err := Domain{}.Classify("")
	if err == nil {
		t.Error("Classify(\"\") expected error, got nil")
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("ip", "1.1.1.1")
	want := "http://ip-api.com/json/1.1.1.1"
	if err != nil || got != want {
		t.Errorf("Locate = (%q, %v), want (%q, nil)", got, err, want)
	}
}

func TestLocateUnknownType(t *testing.T) {
	_, err := Domain{}.Locate("page", "something")
	if err == nil {
		t.Error("Locate with unknown type expected error, got nil")
	}
}

func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	got, err := h.ResolveOn("ipapi", "1.1.1.1")
	if err != nil || got.String() != "ipapi://ip/1.1.1.1" {
		t.Errorf("ResolveOn = (%q, %v), want ipapi://ip/1.1.1.1", got.String(), err)
	}
}
