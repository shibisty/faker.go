package faker

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// GitModule is faker.git: branches, commit messages, SHAs and log entries.
type GitModule struct{ f *Faker }

// Branch returns a branch name such as "array-index".
func (g *GitModule) Branch() string {
	noun := strings.ReplaceAll(g.f.Hacker.Noun(), " ", "-")
	verb := strings.ReplaceAll(g.f.Hacker.Verb(), " ", "-")
	return noun + "-" + verb
}

var (
	gitDays   = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	gitMonths = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
)

// CommitDate returns a date in git log format, such as
// "Mon Nov 7 14:40:58 2022 +0600", within a day before refDate.
func (g *GitModule) CommitDate(refDate ...time.Time) string {
	d := g.f.Date.Recent(DayRangeOptions{Days: Exactly(1), RefDate: first(refDate)})
	tz := int(g.f.Number.intRaw(-11, 12, 1, nil))
	sign := "+"
	if tz < 0 {
		sign = "-"
		tz = -tz
	}
	pad := func(n int) string { return leftPad(strconv.Itoa(n), 2) }
	return gitDays[d.Weekday()] + " " + gitMonths[d.Month()-1] + " " + strconv.Itoa(d.Day()) + " " +
		pad(d.Hour()) + ":" + pad(d.Minute()) + ":" + pad(d.Second()) + " " + strconv.Itoa(d.Year()) +
		" " + sign + pad(tz) + "00"
}

// CommitEntryOptions are the options of Git.CommitEntry.
type CommitEntryOptions struct {
	// Merge adds a "Merge:" line; nil means 20% probability.
	Merge *bool
	// EOL is "CRLF" (default) or "LF".
	EOL     string
	RefDate time.Time
}

var gitUserTrim = regexp.MustCompile(`^[.,:;"\\']|[<>\n]|[.,:;"\\']$`)

// CommitEntry returns an entry of git log.
func (g *GitModule) CommitEntry(opts ...CommitEntryOptions) string {
	o := first(opts)
	var merge bool
	if o.Merge != nil {
		merge = *o.Merge
	} else {
		merge = g.f.Datatype.Boolean(0.2)
	}
	lines := []string{"commit " + g.CommitSha()}
	if merge {
		lines = append(lines, "Merge: "+g.CommitSha(7)+" "+g.CommitSha(7))
	}
	firstName := g.f.Person.FirstName()
	lastName := g.f.Person.LastName()
	fullName := g.f.Person.FullName(FullNameOptions{FirstName: firstName, LastName: lastName})
	username := g.f.Internet.Username(NameOptions{FirstName: firstName, LastName: lastName})
	user := ArrayElement(g.f, []string{fullName, username})
	email := g.f.Internet.Email(EmailOptions{FirstName: firstName, LastName: lastName})
	user = gitUserTrim.ReplaceAllString(user, "")
	lines = append(lines,
		"Author: "+user+" <"+email+">",
		"Date: "+g.CommitDate(o.RefDate),
		"",
		strings.Repeat("\u00a0", 4)+g.CommitMessage(),
		"",
	)
	eol := "\r\n"
	if o.EOL == "LF" {
		eol = "\n"
	}
	return strings.Join(lines, eol)
}

// CommitMessage returns a commit message such as "copy primary capacitor".
func (g *GitModule) CommitMessage() string {
	return g.f.Hacker.Verb() + " " + g.f.Hacker.Adjective() + " " + g.f.Hacker.Noun()
}

// CommitSha returns a commit SHA, 40 hex digits by default.
func (g *GitModule) CommitSha(length ...int) string {
	n := 40
	if len(length) > 0 {
		n = length[0]
	}
	empty := ""
	return g.f.String.Hexadecimal(PrefixedOptions{Length: Exactly(n), Casing: CasingLower, Prefix: &empty})
}

func init() {
	registerMethod("git.branch", func(f *Faker, p []any) any { return f.Git.Branch() })
	registerMethod("git.commitDate", func(f *Faker, p []any) any {
		return f.Git.CommitDate(refDateParam(objParam(param(p, 0))["refDate"]))
	})
	registerMethod("git.commitEntry", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		o := CommitEntryOptions{EOL: optStr(m, "eol", "CRLF"), RefDate: refDateParam(m["refDate"])}
		if v, ok := m["merge"].(bool); ok {
			o.Merge = &v
		}
		return f.Git.CommitEntry(o)
	})
	registerMethod("git.commitMessage", func(f *Faker, p []any) any { return f.Git.CommitMessage() })
	registerMethod("git.commitSha", func(f *Faker, p []any) any {
		return f.Git.CommitSha(int(optNum(objParam(param(p, 0)), "length", 40)))
	})
}
