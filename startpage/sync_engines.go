package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

type searchConfig struct {
	Engines []struct {
		ID       string `json:"id"`
		Name     string `json:"_name"`
		MetaData struct {
			Hidden bool `json:"hidden"`
		} `json:"_metaData"`
	} `json:"engines"`
	MetaData struct {
		DefaultEngineID    string `json:"defaultEngineId"`
		AppDefaultEngineID string `json:"appDefaultEngineId"`
	} `json:"metaData"`
}

type engine struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

var urlTemplates = map[string]string{
	"google":     "https://www.google.com/search?q=%s",
	"ddg":        "https://duckduckgo.com/?q=%s",
	"bing":       "https://www.bing.com/search?q=%s",
	"perplexity": "https://www.perplexity.ai/search?q=%s",
	"wikipedia":  "https://en.wikipedia.org/wiki/Special:Search?search=%s",
	"ebay":       "https://www.ebay.com/sch/i.html?_nkw=%s",
	"mdn":        "https://developer.mozilla.org/en-US/search?q=%s",
}

func lz4DecompressBlock(src []byte) []byte {
	out := make([]byte, 0, len(src)*2)
	i, n := 0, len(src)
	for i < n {
		token := src[i]
		i++
		litLen := int(token >> 4)
		if litLen == 15 {
			for {
				b := src[i]
				i++
				litLen += int(b)
				if b != 255 {
					break
				}
			}
		}
		out = append(out, src[i:i+litLen]...)
		i += litLen
		if i >= n {
			break
		}
		offset := int(src[i]) | (int(src[i+1]) << 8)
		i += 2
		matchLen := int(token&0x0F) + 4
		if (token & 0x0F) == 15 {
			for {
				b := src[i]
				i++
				matchLen += int(b)
				if b != 255 {
					break
				}
			}
		}
		for range matchLen {
			out = append(out, out[len(out)-offset])
		}
	}
	return out
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		fatal("resolve home dir: %v", err)
	}

	searchFile := filepath.Join(home, ".config/mozilla/firefox/h0tb33zd.default-release/search.json.mozlz4")
	data, err := os.ReadFile(searchFile)
	if err != nil {
		fatal("read %s: %v", searchFile, err)
	}
	if len(data) < 12 || !bytes.Equal(data[:8], []byte("mozLz40\x00")) {
		fatal("unexpected header in %s", searchFile)
	}

	raw := lz4DecompressBlock(data[12:])
	var cfg searchConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		fatal("parse search config: %v", err)
	}

	defaultID := cfg.MetaData.DefaultEngineID
	if defaultID == "" {
		defaultID = cfg.MetaData.AppDefaultEngineID
	}
	if defaultID == "" {
		defaultID = "ddg"
	}

	var engines []engine
	for _, e := range cfg.Engines {
		if e.MetaData.Hidden {
			continue
		}
		u, ok := urlTemplates[e.ID]
		if !ok {
			continue
		}
		name := e.Name
		if name == "" {
			name = e.ID
		}
		engines = append(engines, engine{ID: e.ID, Name: name, URL: u})
	}

	sort.SliceStable(engines, func(i, j int) bool {
		return engines[i].ID == defaultID && engines[j].ID != defaultID
	})

	enginesJSON, err := json.MarshalIndent(engines, "    ", "  ")
	if err != nil {
		fatal("marshal engines: %v", err)
	}
	defaultIDJSON, _ := json.Marshal(defaultID)

	block := fmt.Sprintf("// ENGINES_START\n    const DEFAULT_ENGINE_ID = %s;\n    const ENGINES = %s;\n    // ENGINES_END", defaultIDJSON, enginesJSON)

	exeDir, _ := os.Getwd()
	htmlFile := filepath.Join(exeDir, "index.html")
	html, err := os.ReadFile(htmlFile)
	if err != nil {
		fatal("read %s: %v", htmlFile, err)
	}

	re := regexp.MustCompile(`(?s)// ENGINES_START.*?// ENGINES_END`)
	if !re.Match(html) {
		fatal("could not find ENGINES_START/ENGINES_END markers in %s", htmlFile)
	}
	updated := re.ReplaceAll(html, []byte(block))
	if err := os.WriteFile(htmlFile, updated, 0o644); err != nil {
		fatal("write %s: %v", htmlFile, err)
	}

	fmt.Printf("Synced %d enabled engines (default: %s) -> %s\n", len(engines), defaultID, htmlFile)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
