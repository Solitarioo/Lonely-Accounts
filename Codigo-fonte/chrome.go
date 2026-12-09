package main

import (
	"encoding/json"
	"sort"
	"strings"
)

type ChromeProfile struct {
	Dir   string
	Name  string
	Email string
}

// Reads only public Chrome profile display metadata (directory, name, email)
// from Local State to focus the matching browser profile before official OAuth.
func parseChromeProfiles(b []byte) []ChromeProfile {
	var raw struct {
		Profile struct {
			InfoCache map[string]struct {
				Name     string `json:"name"`
				UserName string `json:"user_name"`
			} `json:"info_cache"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil
	}
	var out []ChromeProfile
	for dir, info := range raw.Profile.InfoCache {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		out = append(out, ChromeProfile{
			Dir:   dir,
			Name:  strings.TrimSpace(info.Name),
			Email: canon(info.UserName),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Dir < out[j].Dir
	})
	return out
}

func matchChromeProfile(profiles []ChromeProfile, email string) (ChromeProfile, bool) {
	target := canon(email)
	if target == "" {
		return ChromeProfile{}, false
	}
	for _, p := range profiles {
		if p.Email != "" && canon(p.Email) == target {
			return p, true
		}
	}
	return ChromeProfile{}, false
}
