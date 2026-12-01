package faker

import (
	"encoding/base64"
	"strconv"
	"strings"
)

// ImageModule is faker.image: image URLs and data URIs. The URLs point to
// public services (GitHub avatars, picsum.photos, loremflickr.com, a faker.js
// CDN of portraits), as in faker.js.
type ImageModule struct{ f *Faker }

// Avatar returns a portrait or GitHub avatar URL.
func (m *ImageModule) Avatar() string {
	return ArrayElement(m.f, []func() string{func() string { return m.PersonPortrait() }, m.AvatarGitHub})()
}

// AvatarGitHub returns a GitHub avatar URL.
func (m *ImageModule) AvatarGitHub() string {
	return "https://avatars.githubusercontent.com/u/" + strconv.Itoa(int(m.f.Number.intRaw(0, 100000000, 1, nil)))
}

// PortraitOptions are the options of Image.PersonPortrait.
type PortraitOptions struct {
	Sex  Sex // random by default
	Size int // 512 (default), 256, 128, 64 or 32
}

// PersonPortrait returns the URL of an AI-generated portrait.
func (m *ImageModule) PersonPortrait(opts ...PortraitOptions) string {
	o := first(opts)
	size := o.Size
	if size == 0 {
		size = 512
	}
	sex := o.Sex
	if sex == "" {
		sex = m.f.Person.SexType()
	}
	if sex == SexGeneric {
		sex = m.f.Person.SexType()
	}
	return "https://cdn.jsdelivr.net/gh/faker-js/assets-person-portrait/" + string(sex) + "/" + strconv.Itoa(size) + "/" +
		strconv.Itoa(int(m.f.Number.intRaw(0, 99, 1, nil))) + ".jpg"
}

func (m *ImageModule) dimension(v int) int {
	if v != 0 {
		return v
	}
	return int(m.f.Number.intRaw(1, 3999, 1, nil))
}

// DataURIOptions are the options of Image.DataURI; zero values are random.
type DataURIOptions struct {
	Width, Height int
	Color         string // CSS color; a random hex color by default
	Type          string // "svg-uri" or "svg-base64"
}

// DataURI returns an SVG placeholder image as a data URI.
func (m *ImageModule) DataURI(opts ...DataURIOptions) string {
	o := first(opts)
	w := m.dimension(o.Width)
	h := m.dimension(o.Height)
	color := o.Color
	if color == "" {
		color = m.f.Color.RGB()
	}
	typ := o.Type
	if typ == "" {
		typ = ArrayElement(m.f, []string{"svg-uri", "svg-base64"})
	}
	ws, hs := strconv.Itoa(w), strconv.Itoa(h)
	svg := `<svg xmlns="http://www.w3.org/2000/svg" version="1.1" baseProfile="full" width="` + ws + `" height="` + hs +
		`"><rect width="100%" height="100%" fill="` + color + `"/><text x="` + jsNumber(float64(w)/2) + `" y="` +
		jsNumber(float64(h)/2) + `" font-size="20" alignment-baseline="middle" text-anchor="middle" fill="white">` +
		ws + "x" + hs + `</text></svg>`
	if typ == "svg-uri" {
		return "data:image/svg+xml;charset=UTF-8," + encodeURIComponent(svg)
	}
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

// encodeURIComponent is JavaScript's encodeURIComponent.
func encodeURIComponent(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-_.!~*'()", c) >= 0 {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(leftPad(strconv.FormatUint(uint64(c), 16), 2)))
		}
	}
	return b.String()
}

// ImageSize are the options of Image.URL; zero values are random (1-3999).
type ImageSize struct{ Width, Height int }

// URL returns an image URL (picsum.photos).
func (m *ImageModule) URL(opts ...ImageSize) string {
	o := first(opts)
	w := m.dimension(o.Width)
	h := m.dimension(o.Height)
	no := false
	zero := 0
	return m.URLPicsumPhotos(PicsumOptions{Width: w, Height: h, Grayscale: &no, Blur: &zero})
}

// LoremFlickrOptions are the options of Image.URLLoremFlickr.
type LoremFlickrOptions struct {
	Width, Height int
	Category      string
}

// URLLoremFlickr returns a loremflickr.com URL.
//
// Deprecated in faker.js since 10.1 in favor of image.url.
func (m *ImageModule) URLLoremFlickr(opts ...LoremFlickrOptions) string {
	o := first(opts)
	w := m.dimension(o.Width)
	h := m.dimension(o.Height)
	url := "https://loremflickr.com/" + strconv.Itoa(w) + "/" + strconv.Itoa(h)
	if o.Category != "" {
		url += "/" + o.Category
	}
	return url + "?lock=" + strconv.FormatInt(int64(m.f.Number.intRaw(0, MaxSafeInteger, 1, nil)), 10)
}

// PicsumOptions are the options of Image.URLPicsumPhotos; nil and zero
// values are random.
type PicsumOptions struct {
	Width, Height int
	Grayscale     *bool
	Blur          *int // 0 (none) to 10
}

// URLPicsumPhotos returns a picsum.photos URL.
func (m *ImageModule) URLPicsumPhotos(opts ...PicsumOptions) string {
	o := first(opts)
	w := m.dimension(o.Width)
	h := m.dimension(o.Height)
	var gray bool
	if o.Grayscale != nil {
		gray = *o.Grayscale
	} else {
		gray = m.f.Datatype.Boolean()
	}
	var blur int
	if o.Blur != nil {
		blur = *o.Blur
	} else {
		blur = int(m.f.Number.intRaw(0, 10, 1, nil))
	}
	url := "https://picsum.photos/seed/" + m.f.String.Alphanumeric(AlphaOptions{Length: Between(5, 10)}) +
		"/" + strconv.Itoa(w) + "/" + strconv.Itoa(h)
	validBlur := blur >= 1 && blur <= 10
	if gray || validBlur {
		url += "?"
		if gray {
			url += "grayscale"
		}
		if gray && validBlur {
			url += "&"
		}
		if validBlur {
			url += "blur=" + strconv.Itoa(blur)
		}
	}
	return url
}

func init() {
	dims := func(m map[string]any) (int, int) { return int(optNum(m, "width", 0)), int(optNum(m, "height", 0)) }
	registerMethod("image.avatar", func(f *Faker, p []any) any { return f.Image.Avatar() })
	registerMethod("image.avatarGitHub", func(f *Faker, p []any) any { return f.Image.AvatarGitHub() })
	registerMethod("image.personPortrait", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return f.Image.PersonPortrait(PortraitOptions{Sex: Sex(optStr(m, "sex", "")), Size: int(optNum(m, "size", 512))})
	})
	registerMethod("image.dataUri", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		w, h := dims(m)
		return f.Image.DataURI(DataURIOptions{Width: w, Height: h, Color: optStr(m, "color", ""), Type: optStr(m, "type", "")})
	})
	registerMethod("image.url", func(f *Faker, p []any) any {
		w, h := dims(objParam(param(p, 0)))
		return f.Image.URL(ImageSize{Width: w, Height: h})
	})
	registerMethod("image.urlLoremFlickr", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		w, h := dims(m)
		return f.Image.URLLoremFlickr(LoremFlickrOptions{Width: w, Height: h, Category: optStr(m, "category", "")})
	})
	registerMethod("image.urlPicsumPhotos", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		w, h := dims(m)
		o := PicsumOptions{Width: w, Height: h}
		if v, ok := m["grayscale"].(bool); ok {
			o.Grayscale = &v
		}
		if v, ok := m["blur"].(float64); ok {
			o.Blur = Ptr(int(v))
		}
		return f.Image.URLPicsumPhotos(o)
	})
}
