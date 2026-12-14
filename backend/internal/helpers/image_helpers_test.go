package helpers

import "testing"

func TestFirstImage(t *testing.T) {
	cases := []struct{ in, want string }{
		{`<p>x</p><figure><img alt="" src="https://a/b.jpg" /></figure>`, "https://a/b.jpg"},
		{`<p>tanpa gambar</p>`, ""},
		{`<img src="first.png"><img src="second.png">`, "first.png"},
	}
	for _, c := range cases {
		if got := FirstImage(c.in); got != c.want {
			t.Errorf("FirstImage(%q) = %q, mau %q", c.in, got, c.want)
		}
	}
}
