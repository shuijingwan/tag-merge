package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Completed SWQ journal entries provide authoritative old and retained URLs.
type redirect struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type journal struct {
	Status    string     `json:"status"`
	Redirects []redirect `json:"redirects"`
}

func parseURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.Port() != "" || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(raw, "\r\n\t\x00$") {
		return nil, fmt.Errorf("invalid path-based tag URL %q", raw)
	}
	return u, nil
}

// Nginx's $uri is decoded, and $host has no port. Preserve host and path case.
func urlKey(u *url.URL) string {
	return strings.ToLower(u.Hostname()) + strings.TrimRight(u.Path, "/")
}

func readJournals(paths []string) ([]journal, error) {
	var journals []journal
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var j journal
		if err := json.Unmarshal(data, &j); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if j.Status != "completed" {
			return nil, fmt.Errorf("%s: only completed merge journals may generate redirects", path)
		}
		journals = append(journals, j)
	}
	return journals, nil
}

func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func render(w io.Writer, journals []journal) error {
	bySource := make(map[string]string)
	for _, j := range journals {
		if j.Status != "completed" {
			return fmt.Errorf("unfinished journal")
		}
		for _, r := range j.Redirects {
			from, err := parseURL(r.From)
			if err != nil {
				return err
			}
			to, err := parseURL(r.To)
			if err != nil {
				return err
			}
			key := urlKey(from)
			if key == urlKey(to) {
				continue
			}
			if old, exists := bySource[key]; exists && old != to.String() {
				return fmt.Errorf("conflicting targets for %s", key)
			}
			bySource[key] = to.String()
		}
	}
	keys := make([]string, 0, len(bySource))
	for key := range bySource {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	// Validate and collapse chains before writing any output.
	final := make(map[string]string, len(keys))
	for _, key := range keys {
		seen := map[string]bool{key: true}
		target := bySource[key]
		for {
			u, err := parseURL(target)
			if err != nil {
				return err
			}
			next := urlKey(u)
			if seen[next] {
				return fmt.Errorf("redirect cycle for %s", key)
			}
			seen[next] = true
			if successor, exists := bySource[next]; exists {
				target = successor
			} else {
				break
			}
		}
		final[key] = target
	}
	var out strings.Builder
	out.WriteString(`# Generated from completed SWQ multilingual tag merge journals.
# Review alongside the existing production maps before enabling.
# Server-level use: if ($swq_multilingual_tag_redirect != "") { return 301 $swq_multilingual_tag_redirect$is_args$args; }
map "$host:$uri" $swq_multilingual_tag_redirect {
    default "";
`)
	// Keys combine host and path with a colon, matching "$host:$uri" exactly.
	for _, key := range keys {
		parts := strings.SplitN(key, "/", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid archive path %s", key)
		}
		pattern := "~^" + regexp.QuoteMeta(parts[0]+":/"+parts[1]) + "/?$"
		fmt.Fprintf(&out, "    %s %s;\n", quote(pattern), quote(final[key]))
	}
	out.WriteString("}\n")
	_, err := io.WriteString(w, out.String())
	return err
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: nginx-redirect completed-journal.json [more-journals.json ...]")
		os.Exit(2)
	}
	journals, err := readJournals(os.Args[1:])
	if err == nil {
		err = render(os.Stdout, journals)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
