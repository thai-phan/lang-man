package phonetics

import "testing"

func TestIPAToRespelling(t *testing.T) {
	cases := []struct {
		ipa      string
		fallback string
		want     string
	}{
		{"/ˈmɪdˌnaɪt/", "midnight", "MID-nyt"},
		{"/ɔɪl/", "oil", "oyl"},
		{"/ðə/", "the", "thuh"},
		{"/ˈbɜː(ɹ)nd/", "burned", "BERND"},
		{"/bɝnd/", "burned", "bernd"},
		{"//", "fallback", "fallback"},
	}
	for _, tc := range cases {
		if got := IPAToRespelling(tc.ipa, tc.fallback); got != tc.want {
			t.Errorf("IPAToRespelling(%q, %q) = %q, want %q", tc.ipa, tc.fallback, got, tc.want)
		}
	}
}
