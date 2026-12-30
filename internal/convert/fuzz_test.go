package convert

import "testing"

// What the functions accept is a stable name: ASCII and Unicode forms convert into each
// other and do not change when converted again
func FuzzConvert(f *testing.F) {
	for _, seed := range []string{
		"münchen.de.", "XN--BCHER-KVA.DE", "_acme-challenge.שלום.com", "*.faß.de", "@",
		"é--a.de", "xn--bücher-kva.de", "ｘｎ－－bücher-.de", "a\u200cb.de", "１é.שלום", "ﬁ｡de",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		ascii, errASCII := ToASCII(name)
		unicode, errUnicode := ToUnicode(name)
		if (errASCII == nil) != (errUnicode == nil) {
			t.Fatalf("%q: ToASCII error %v, ToUnicode error %v", name, errASCII, errUnicode)
		}
		if errASCII != nil {
			return
		}
		if !isASCII(ascii) || len(ascii) > 254 {
			t.Fatalf("ToASCII(%q) = %q", name, ascii)
		}
		for _, form := range []string{ascii, unicode} {
			if got, err := ToASCII(form); err != nil || got != ascii {
				t.Fatalf("%q: ToASCII(%q) = %q, %v; want %q", name, form, got, err, ascii)
			}
			if got, err := ToUnicode(form); err != nil || got != unicode {
				t.Fatalf("%q: ToUnicode(%q) = %q, %v; want %q", name, form, got, err, unicode)
			}
		}
	})
}
