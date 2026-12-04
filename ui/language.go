package ui

import (
	"fmt"
	"net/http"
	"strings"
)

// Language identifies a complete set of end-user texts.
type Language string

const (
	German  Language = "de"
	English Language = "en"
)

func (lang Language) supported() bool {
	return lang == German || lang == English
}

func ValidateLanguage(_ string, value *string) error {
	if Language(*value).supported() {
		return nil
	}
	return fmt.Errorf("unsupported organization language %q (supported: de, en)", *value)
}

// OrganizationLanguage accepts the configured UI languages and defaults to German
// for existing configurations without a supported value.
func OrganizationLanguage(value string) Language {
	lang := Language(value)
	if lang.supported() {
		return lang
	}
	return German
}

func (lang Language) Text(german, english string) string {
	if lang == English {
		return english
	}
	return german
}

// RequestLanguage chooses the best supported range, using header order for ties.
func RequestLanguage(r *http.Request, organization string) Language {
	type preference struct {
		weight int
		order  int
	}
	prefs := map[Language]preference{}
	wildcard := preference{weight: -1}
	order := 0
	for _, header := range r.Header.Values("Accept-Language") {
		for _, item := range strings.Split(header, ",") {
			order++
			tag, parameter, hasParameter := strings.Cut(item, ";")
			tag = strings.ToLower(strings.TrimSpace(tag))
			weight := 1000
			if hasParameter {
				name, value, ok := strings.Cut(strings.TrimSpace(parameter), "=")
				if !ok || !strings.EqualFold(strings.TrimSpace(name), "q") {
					continue
				}
				weight = languageWeight(strings.TrimSpace(value))
				if weight < 0 {
					continue
				}
			}
			candidate := preference{weight, order}
			if tag == "*" {
				if weight > wildcard.weight {
					wildcard = candidate
				}
				continue
			}
			valid := true
			for _, part := range strings.Split(tag, "-") {
				if part == "" || len(part) > 8 || strings.ContainsFunc(part, func(c rune) bool {
					return (c < 'a' || c > 'z') && (c < '0' || c > '9')
				}) {
					valid = false
					break
				}
			}
			primary, _, _ := strings.Cut(tag, "-")
			lang := Language(primary)
			if !valid || !lang.supported() {
				continue
			}
			if previous, ok := prefs[lang]; !ok || weight > previous.weight {
				prefs[lang] = candidate
			}
		}
	}

	fallback := OrganizationLanguage(organization)
	chosen, best := fallback, preference{}
	for _, lang := range []Language{German, English} {
		pref, ok := prefs[lang]
		if !ok {
			pref = wildcard
		}
		if pref.weight > 0 && (pref.weight > best.weight || pref.weight == best.weight &&
			(pref.order < best.order || pref.order == best.order && lang == fallback)) {
			chosen, best = lang, pref
		}
	}
	return chosen
}

func languageWeight(value string) int {
	whole, fraction, _ := strings.Cut(value, ".")
	if (whole != "0" && whole != "1") || len(fraction) > 3 {
		return -1
	}
	weight, place := 0, 100
	for _, digit := range fraction {
		if digit < '0' || digit > '9' || (whole == "1" && digit != '0') {
			return -1
		}
		weight += int(digit-'0') * place
		place /= 10
	}
	if whole == "1" {
		return 1000
	}
	return weight
}

// SetHeaders marks responses that depend on the browser preferences.
func (lang Language) SetHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Language", string(lang))
	w.Header().Add("Vary", "Accept-Language")
}
