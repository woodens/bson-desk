package scripts

import (
	"bufio"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

const maxOutputBytes = 128 << 10

// A diagnostic can echo a malformed URI containing punctuation or spaces.
// Omit the rest of that line rather than guess where the credentials end.
var mongoURI = regexp.MustCompile(`(?i)mongodb(?:\+srv)?://[^\n]*`)

type redactor struct{ secrets *strings.Replacer }

func newRedactor(uri string) redactor {
	secrets := map[string]bool{}
	add := func(secret string) {
		for _, s := range strings.FieldsFunc(secret, func(r rune) bool { return r == '\r' || r == '\n' }) {
			secrets[s] = true
		}
		if secret != "" {
			// Diagnostics may quote a URI or password as a JS/JSON string.
			quoted, _ := json.Marshal(secret)
			secrets[string(quoted[1:len(quoted)-1])] = true
			secrets[strings.ReplaceAll(strings.ReplaceAll(secret, `\`, `\\`), `'`, `\'`)] = true
		}
	}
	add(uri)
	_, address, _ := strings.Cut(uri, "://")
	authority, _, _ := strings.Cut(address, "/")
	authority, _, _ = strings.Cut(authority, "?")
	if i := strings.LastIndexByte(authority, '@'); i >= 0 {
		if _, password, ok := strings.Cut(authority[:i], ":"); ok {
			add(password)
			if decoded, err := url.PathUnescape(password); err == nil {
				add(decoded)
			}
		}
	}
	if _, query, ok := strings.Cut(address, "?"); ok {
		values, _ := url.ParseQuery(query)
		for key, entries := range values {
			switch strings.ToLower(key) {
			case "tlscertificatekeyfilepassword", "authmechanismproperties", "proxypassword":
				for _, value := range entries {
					add(value)
					add(url.QueryEscape(value))
				}
			}
		}
	}
	var keys []string
	for s := range secrets {
		keys = append(keys, s)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	pairs := make([]string, 0, 2*len(keys))
	for _, s := range keys {
		pairs = append(pairs, s, "[redacted]")
	}
	return redactor{strings.NewReplacer(pairs...)}
}

func (r redactor) clean(line string) string {
	return strings.ToValidUTF8(r.secrets.Replace(mongoURI.ReplaceAllString(line, "[redacted]")), "\uFFFD")
}

type outputCapture struct {
	redact    redactor
	emit      func(string)
	text      strings.Builder
	truncated bool
}

func (c *outputCapture) add(line string) {
	if line == "" || line == "\n" || c.truncated {
		return
	}
	line = c.redact.clean(line)
	const note = "[output truncated]\n"
	if len(line) > maxOutputBytes-len(note)-c.text.Len() {
		c.truncated = true
		line = note
	}
	c.text.WriteString(line)
	if c.emit != nil {
		c.emit(line)
	}
}

// Drop an entire oversized line instead of exposing an unredactable prefix.
// Keep draining so a long line cannot consume a following step signal.
func readOutputLine(reader *bufio.Reader) (string, bool, error) {
	var line strings.Builder
	oversized := false
	for {
		part, err := reader.ReadSlice('\n')
		if !oversized && len(part)+line.Len() <= maxOutputBytes {
			line.Write(part)
		} else {
			oversized = true
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return line.String(), oversized, err
		}
	}
}
