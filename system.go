package faker

import (
	"strconv"
	"strings"
)

// SystemModule is faker.system: file names, paths, MIME types, cron
// expressions, network interfaces and versions.
type SystemModule struct{ f *Faker }

// Semver returns a semantic version such as "4.12.7".
func (s *SystemModule) Semver() string {
	n := func(max float64) string { return strconv.Itoa(int(s.f.Number.intRaw(0, max, 1, nil))) }
	major := n(9)
	minor := n(20)
	patch := n(20)
	return major + "." + minor + "." + patch
}

var (
	commonMimeTypes = []string{"application/pdf", "audio/mpeg", "audio/wav", "image/png", "image/jpeg",
		"image/gif", "video/mp4", "video/mpeg", "text/html"}
	commonFileTypes = []string{"video", "audio", "image", "text", "application"}
)

func (s *SystemModule) mimeTypes() map[string]any { return s.f.defMap("system", "mime_type") }

func mimeExtensions(v any) []string {
	m, _ := v.(map[string]any)
	return toStrings(m["extensions"])
}

// CommonFileExt returns the extension of a common file type, such as "pdf".
func (s *SystemModule) CommonFileExt() string {
	return s.FileExt(ArrayElement(s.f, commonMimeTypes))
}

// CommonFileName returns a file name with a common extension, or with ext.
func (s *SystemModule) CommonFileName(ext ...string) string {
	name := s.FileName(Exactly(0))
	e := first(ext)
	if e == "" {
		e = s.CommonFileExt()
	}
	return name + "." + e
}

// CommonFileType returns "video", "audio", "image", "text" or "application".
func (s *SystemModule) CommonFileType() string { return ArrayElement(s.f, commonFileTypes) }

// CronOptions are the options of System.Cron.
type CronOptions struct {
	IncludeYear        bool
	IncludeNonStandard bool // may return "@daily" and similar
}

// Cron returns a cron expression such as "15 3 * * MON".
func (s *SystemModule) Cron(opts ...CronOptions) string {
	o := first(opts)
	f := s.f
	num := func(min, max float64) string { return strconv.Itoa(int(f.Number.intRaw(min, max, 1, nil))) }
	minutes := []string{num(0, 59), "*"}
	hours := []string{num(0, 23), "*"}
	days := []string{num(1, 31), "*", "?"}
	months := []string{num(1, 12), "*"}
	dow := num(0, 6)
	daysOfWeek := []string{dow, ArrayElement(f, []string{"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"}), "*", "?"}
	years := []string{num(1970, 2099), "*"}

	minute := ArrayElement(f, minutes)
	hour := ArrayElement(f, hours)
	day := ArrayElement(f, days)
	month := ArrayElement(f, months)
	dayOfWeek := ArrayElement(f, daysOfWeek)
	if day == "?" && dayOfWeek == "?" {
		dayOfWeek = "*"
	}
	year := ArrayElement(f, years)
	expr := minute + " " + hour + " " + day + " " + month + " " + dayOfWeek
	if o.IncludeYear {
		expr += " " + year
	}
	if !o.IncludeNonStandard || f.Datatype.Boolean() {
		return expr
	}
	return ArrayElement(f, []string{"@annually", "@daily", "@hourly", "@monthly", "@reboot", "@weekly", "@yearly"})
}

// DirectoryPath returns a directory such as "/etc/mail".
func (s *SystemModule) DirectoryPath() string { return s.f.pickDef("system", "directory_path") }

// FileExt returns a file extension, of mimeType if given.
func (s *SystemModule) FileExt(mimeType ...string) string {
	types := s.mimeTypes()
	if len(mimeType) > 0 {
		entry, ok := types[mimeType[0]]
		if !ok || entry == nil {
			throwf("MIME type %s is not supported.", mimeType[0])
		}
		return ArrayElement(s.f, mimeExtensions(entry))
	}
	seen := map[string]bool{}
	var all []string
	for _, k := range jsKeys(types) {
		for _, e := range mimeExtensions(types[k]) {
			if !seen[e] {
				seen[e] = true
				all = append(all, e)
			}
		}
	}
	return ArrayElement(s.f, all)
}

// FileName returns a file name such as "self_enabling_accountability.toml";
// extensionCount defaults to 1.
func (s *SystemModule) FileName(extensionCount ...Length) string {
	words := strings.ToLower(s.f.Word.Words())
	var b strings.Builder
	for _, r := range words {
		switch {
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_':
			b.WriteRune(r)
		case r >= 0x10000:
			b.WriteString("__") // two UTF-16 code units, as /\W/g sees them
		default:
			b.WriteByte('_')
		}
	}
	exts := Multiple(s.f, func(int) string { return s.FileExt() }, first(extensionCount).or(Exactly(1)))
	if len(exts) == 0 {
		return b.String()
	}
	return b.String() + "." + strings.Join(exts, ".")
}

// FilePath returns a file path such as "/usr/local/src/money.dotx".
func (s *SystemModule) FilePath() string { return s.DirectoryPath() + "/" + s.FileName() }

// FileType returns the type part of a MIME type, such as "audio".
func (s *SystemModule) FileType() string {
	seen := map[string]bool{}
	var types []string
	for _, k := range jsKeys(s.mimeTypes()) {
		t, _, _ := strings.Cut(k, "/")
		if !seen[t] {
			seen[t] = true
			types = append(types, t)
		}
	}
	return ArrayElement(s.f, types)
}

// MimeType returns a MIME type such as "video/vnd.vivo".
func (s *SystemModule) MimeType() string { return ArrayElement(s.f, jsKeys(s.mimeTypes())) }

// NetworkInterfaceOptions are the options of System.NetworkInterface.
type NetworkInterfaceOptions struct {
	// Type is "en" (ethernet), "wl" (wlan) or "ww" (wwan); random by default.
	Type string
	// Schema is "index", "slot", "mac" or "pci"; random by default.
	Schema string
}

var interfaceSchemas = map[string]string{"index": "o", "slot": "s", "mac": "x", "pci": "p"}

// NetworkInterface returns a predictable network interface name such as "enp0s3".
func (s *SystemModule) NetworkInterface(opts ...NetworkInterfaceOptions) string {
	o := first(opts)
	f := s.f
	typ := o.Type
	if typ == "" {
		typ = ArrayElement(f, []string{"en", "wl", "ww"})
	}
	schema := o.Schema
	if schema == "" {
		schema = ArrayElement(f, []string{"index", "slot", "mac", "pci"})
	}
	maybe := func(prefix string) string {
		v, _ := Maybe(f, func() string { return prefix + f.String.NumericN(1) })
		return v
	}
	prefix, suffix := "", ""
	switch schema {
	case "index":
		suffix = f.String.NumericN(1)
	case "slot":
		suffix = f.String.NumericN(1)
		suffix += maybe("f")
		suffix += maybe("d")
	case "mac":
		suffix = f.Internet.MAC("")
	case "pci":
		prefix = maybe("P")
		suffix = f.String.NumericN(1) + "s" + f.String.NumericN(1)
		suffix += maybe("f")
		suffix += maybe("d")
	}
	return prefix + typ + interfaceSchemas[schema] + suffix
}

func init() {
	sm := func(f *Faker) *SystemModule { return f.System }
	registerMethod("system.semver", func(f *Faker, p []any) any { return sm(f).Semver() })
	registerMethod("system.commonFileExt", func(f *Faker, p []any) any { return sm(f).CommonFileExt() })
	registerMethod("system.commonFileName", func(f *Faker, p []any) any {
		s, _ := param(p, 0).(string)
		return sm(f).CommonFileName(s)
	})
	registerMethod("system.commonFileType", func(f *Faker, p []any) any { return sm(f).CommonFileType() })
	registerMethod("system.cron", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return sm(f).Cron(CronOptions{IncludeYear: optBool(m, "includeYear", false), IncludeNonStandard: optBool(m, "includeNonStandard", false)})
	})
	registerMethod("system.directoryPath", func(f *Faker, p []any) any { return sm(f).DirectoryPath() })
	registerMethod("system.fileExt", func(f *Faker, p []any) any {
		if s, ok := param(p, 0).(string); ok {
			return sm(f).FileExt(s)
		}
		return sm(f).FileExt()
	})
	registerMethod("system.fileName", func(f *Faker, p []any) any {
		return sm(f).FileName(lengthParam(objParam(param(p, 0))["extensionCount"], Exactly(1)))
	})
	registerMethod("system.filePath", func(f *Faker, p []any) any { return sm(f).FilePath() })
	registerMethod("system.fileType", func(f *Faker, p []any) any { return sm(f).FileType() })
	registerMethod("system.mimeType", func(f *Faker, p []any) any { return sm(f).MimeType() })
	registerMethod("system.networkInterface", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return sm(f).NetworkInterface(NetworkInterfaceOptions{Type: optStr(m, "interfaceType", ""), Schema: optStr(m, "interfaceSchema", "")})
	})
}
