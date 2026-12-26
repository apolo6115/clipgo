package clipboard

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestDetectSession(t *testing.T) {
	cases := []struct {
		name           string
		sessionType    string
		waylandDisplay string
		want           Session
	}{
		{name: "explicit x11", sessionType: "x11", waylandDisplay: "", want: SessionX11},
		{name: "explicit wayland", sessionType: "wayland", waylandDisplay: "", want: SessionWayland},
		{name: "uppercase wayland", sessionType: "Wayland", waylandDisplay: "", want: SessionWayland},
		{name: "wayland display fallback", sessionType: "", waylandDisplay: "wayland-0", want: SessionWayland},
		{name: "empty defaults to x11", sessionType: "", waylandDisplay: "", want: SessionX11},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := detectSession(tc.sessionType, tc.waylandDisplay); got != tc.want {
				t.Fatalf("detectSession(%q, %q) = %q, want %q", tc.sessionType, tc.waylandDisplay, got, tc.want)
			}
		})
	}
}

func TestParseMIMELinesAndFilters(t *testing.T) {
	mimes := parseMIMELines("text/plain;charset=utf-8\nx-kde-passwordManagerHint\n\n")
	if !hasAnyMIMEList(mimes, sensitiveMIMETypes) {
		t.Fatalf("expected sensitive MIME filter to match %v", mimes)
	}

	imgMimes := parseMIMELines("image/png\nimage/jpeg\n")
	if !hasAnyMIMEList(imgMimes, imageMIMETypes) {
		t.Fatalf("expected image MIME filter to match %v", imgMimes)
	}
	if hasAnyMIMEList(imgMimes, sensitiveMIMETypes) {
		t.Fatalf("did not expect image MIMEs to trigger sensitive filter")
	}
}

func TestDecodePNGSize(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	w, h := decodePNGSize(buf.Bytes())
	if w != 3 || h != 2 {
		t.Fatalf("decodePNGSize valid = (%d, %d), want (3, 2)", w, h)
	}

	w, h = decodePNGSize([]byte("not-a-png"))
	if w != 0 || h != 0 {
		t.Fatalf("decodePNGSize invalid = (%d, %d), want (0, 0)", w, h)
	}
}

func TestReadLimited(t *testing.T) {
	data, over, err := readLimited(bytes.NewReader([]byte("abc")), 5)
	if err != nil || over || string(data) != "abc" {
		t.Fatalf("under limit got (%q, %v, %v)", data, over, err)
	}

	data, over, err = readLimited(bytes.NewReader([]byte("abcde")), 5)
	if err != nil || over || string(data) != "abcde" {
		t.Fatalf("exact limit got (%q, %v, %v)", data, over, err)
	}

	data, over, err = readLimited(bytes.NewReader([]byte("abcdef")), 5)
	if err != nil || !over || data != nil {
		t.Fatalf("over limit got (%q, %v, %v), want (nil, true, nil)", data, over, err)
	}
}
