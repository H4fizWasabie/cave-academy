// Command publish-core turns the private NLP vault into SQL that replaces the
// "core:<bot>" rows of knowledge_docs (see docs/spec.md, "NLP core").
//
//	go run ./cmd/publish-core <vault-dir> > core.sql
//
// The SQL goes to stdout, a summary to stderr. The vault is never copied into
// the repo.
package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/H4fizWasabie/cave-academy/internal/site"
)

type page struct {
	nama, semakan string
	bots          []string
	text          string
}

var (
	wikilink = regexp.MustCompile(`\[\[([^\]|]+)(?:\|([^\]]+))?\]\]`)
	titleRe  = regexp.MustCompile(`(?m)^# .*$`)
)

// parsePage reads one vault page. name is the file name, for error messages.
func parsePage(name, src string) (page, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	parts := strings.SplitN(src, "---\n", 3)
	if len(parts) < 3 || strings.TrimSpace(parts[0]) != "" {
		return page{}, fmt.Errorf("%s: no frontmatter", name)
	}
	var p page
	for _, line := range strings.Split(parts[1], "\n") {
		k, v, _ := strings.Cut(line, ":")
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "nama":
			p.nama = v
		case "semakan":
			p.semakan = v
		case "bot":
			for _, b := range strings.Split(strings.Trim(v, "[]"), ",") {
				if b = strings.TrimSpace(b); b != "" {
					if !validBot(b) {
						return page{}, fmt.Errorf("%s: unknown bot %q", name, b)
					}
					p.bots = append(p.bots, b)
				}
			}
		}
	}
	body := parts[2]
	if i := strings.Index(body, "**Sumber:**"); i >= 0 {
		body = body[:i]
	}
	body = wikilink.ReplaceAllStringFunc(body, func(m string) string {
		g := wikilink.FindStringSubmatch(m)
		if g[2] != "" {
			return g[2]
		}
		return g[1]
	})
	body = titleRe.ReplaceAllStringFunc(body, func(m string) string {
		title := strings.TrimPrefix(m, "# ")
		if p.nama == "" || strings.Contains(p.nama, title) { // nama often already holds the English name
			return "## " + cmp.Or(p.nama, title)
		}
		return "## " + title + ": " + p.nama
	})
	p.text = strings.TrimSpace(body)
	if strings.ContainsRune(p.text, 0) {
		return page{}, fmt.Errorf("%s: contains NUL", name)
	}
	return p, nil
}

func validBot(slug string) bool {
	for _, s := range site.BotSlugs() {
		if s == slug {
			return true
		}
	}
	return false
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// build returns the SQL and the stderr summary for the pages in <vault>/core.
func build(vault string) (sql, summary string, err error) {
	files, err := filepath.Glob(filepath.Join(vault, "core", "*.md"))
	if err != nil {
		return "", "", err
	}
	sort.Strings(files) // stable output keeps the prompt prefix cacheable
	perBot := map[string][]string{}
	var skipped []string
	belum := 0
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return "", "", err
		}
		name := filepath.Base(f)
		p, err := parsePage(name, string(raw))
		if err != nil {
			return "", "", err
		}
		if p.semakan == "perlu sumber" {
			skipped = append(skipped, name)
			continue
		}
		if p.semakan == "belum" {
			belum++
		}
		for _, b := range p.bots {
			perBot[b] = append(perBot[b], p.text)
		}
	}

	var sb, sum strings.Builder
	sb.WriteString("BEGIN;\n" +
		"DELETE FROM knowledge_chunks WHERE bot LIKE 'core:%';\n" +
		"DELETE FROM knowledge_docs WHERE bot LIKE 'core:%';\n")
	for _, slug := range site.BotSlugs() {
		pages := perBot[slug]
		if len(pages) == 0 {
			continue
		}
		content := strings.Join(pages, "\n\n")
		fmt.Fprintf(&sb, "INSERT INTO knowledge_docs (bot, title, content) VALUES (%s, %s, %s);\n",
			quote("core:"+slug), quote(fmt.Sprintf("Teras NLP (%d komponen)", len(pages))), quote(content))
		fmt.Fprintf(&sum, "%s: %d pages, %d bytes\n", slug, len(pages), len(content))
	}
	sb.WriteString("COMMIT;\n")
	fmt.Fprintf(&sum, "skipped (perlu sumber): %s\npublished still semakan belum: %d\n", strings.Join(skipped, ", "), belum)
	return sb.String(), sum.String(), nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: publish-core <vault-dir> > core.sql")
		os.Exit(2)
	}
	sql, summary, err := build(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "publish-core:", err)
		os.Exit(1)
	}
	fmt.Print(sql)
	fmt.Fprint(os.Stderr, summary)
}
