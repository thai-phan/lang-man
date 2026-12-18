package phonetics

import "strings"

// IPAToRespelling converts an IPA transcription into a readable respelling.
func IPAToRespelling(ipa string, fallback string) string {
	trimmed := strings.Trim(ipa, "/[] ")
	if trimmed == "" {
		return fallback
	}
	res := ipaReplacer.Replace(trimmed)
	res = strings.Trim(res, "-")
	if res == "" {
		return fallback
	}
	// Uppercase stressed first syllable if primary stress marker was at start.
	if strings.Contains(ipa, "ˈ") {
		parts := strings.Split(res, "-")
		if len(parts) > 0 {
			parts[0] = strings.ToUpper(parts[0])
		}
		return strings.Join(parts, "-")
	}
	return res
}
