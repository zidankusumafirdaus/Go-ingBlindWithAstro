package helpers

import "regexp"

var imgSrc = regexp.MustCompile(`(?i)<img[^>]+src="([^"]+)"`)

// FirstImage mengembalikan URL gambar pertama di HTML, atau "" bila tidak ada.
// ponytail: hanya menangani atribut src berkutip ganda (format Medium).
func FirstImage(html string) string {
	m := imgSrc.FindStringSubmatch(html)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}
