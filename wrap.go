package wordwrap

import "strings"

// Wrap 把文本按 width 列宽折行，优先在词边界断，单个词超过 width 时在词内硬断。
// 多个连续换行原样保留。返回的每行不含换行符。
func Wrap(text string, width int) []string {
	if width <= 0 {
		return strings.Split(text, "\n")
	}
	var out []string
	for _, para := range strings.Split(text, "\n") {
		out = append(out, wrapLine(para, width)...)
	}
	return out
}

func wrapLine(line string, width int) []string {
	if line == "" {
		return []string{""}
	}
	var lines []string
	var cur strings.Builder
	words := strings.Fields(line)
	if len(words) == 0 {
		return []string{""}
	}
	for _, w := range words {
		// 单个词本身就比宽度长，按宽度硬切成几段
		if displayLen(w) > width {
			if cur.Len() > 0 {
				lines = append(lines, cur.String())
				cur.Reset()
			}
			for len(w) > 0 {
				take := takeRunes(w, width)
				lines = append(lines, take)
				w = w[len([]rune(take)):]
			}
			continue
		}
		add := w
		if cur.Len() > 0 {
			add = " " + w
		}
		if displayLen(cur.String()+add) > width {
			lines = append(lines, cur.String())
			cur.Reset()
			cur.WriteString(w)
		} else {
			cur.WriteString(add)
		}
	}
	if cur.Len() > 0 {
		lines = append(lines, cur.String())
	}
	return lines
}

func displayLen(s string) int {
	return len([]rune(s))
}

// takeRunes 取前 n 个 rune（中文等算一个）。
func takeRunes(s string, n int) string {
	r := []rune(s)
	if n >= len(r) {
		return s
	}
	return string(r[:n])
}
