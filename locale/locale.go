package locale

var current = "en"
var packs = map[string]*Pack{}

type Pack struct {
	UI     map[string]string
	Dialog map[string]map[string][]string // [trigger][tone][]lines
	Night  map[string][]string            // [tone][]lines
}

func Register(lang string, p *Pack) { packs[lang] = p }

func Set(lang string) {
	if _, ok := packs[lang]; ok {
		current = lang
	}
}

func Get() string { return current }

func T(key string) string {
	if p, ok := packs[current]; ok {
		if v, ok := p.UI[key]; ok {
			return v
		}
	}
	if current != "en" {
		if p, ok := packs["en"]; ok {
			if v, ok := p.UI[key]; ok {
				return v
			}
		}
	}
	return key
}

func Dialog(trigger, tone string) []string {
	if p, ok := packs[current]; ok {
		if byTone, ok := p.Dialog[trigger]; ok {
			if lines, ok := byTone[tone]; ok {
				return lines
			}
		}
	}
	if current != "en" {
		if p, ok := packs["en"]; ok {
			if byTone, ok := p.Dialog[trigger]; ok {
				if lines, ok := byTone[tone]; ok {
					return lines
				}
			}
		}
	}
	return nil
}

func NightLines(tone string) []string {
	if p, ok := packs[current]; ok {
		if lines, ok := p.Night[tone]; ok {
			return lines
		}
	}
	if current != "en" {
		if p, ok := packs["en"]; ok {
			if lines, ok := p.Night[tone]; ok {
				return lines
			}
		}
	}
	return nil
}

func Available() []string {
	out := make([]string, 0, len(packs))
	for k := range packs {
		out = append(out, k)
	}
	return out
}
