// Package panelcatalog reads the same Rev3 model table compiled by ESP-IDF.
package panelcatalog

import (
	_ "embed"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

//go:embed catalog.def
var definitions string

type Profile struct {
	ID                    uint32
	Name                  string
	Width, Height, Passes int
	Version               uint16
	MinimumFullMS         uint32
}

var profiles = parse(definitions)
var entry = regexp.MustCompile(`^EP_PANEL(?:_LEGACY)?\(([0-9]+), "([a-z0-9.-]+)", ([0-9]+), ([0-9]+), ([12]), [a-zA-Z0-9_]+, ([0-9]+)\)$`)

func parse(source string) []Profile {
	var result []Profile
	for _, line := range strings.Split(source, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		fields := entry.FindStringSubmatch(line)
		if fields == nil {
			panic(fmt.Sprintf("invalid compiled panel entry %q", line))
		}
		num := func(i int) uint32 {
			v, err := strconv.ParseUint(fields[i], 10, 32)
			if err != nil {
				panic(err)
			}
			return uint32(v)
		}
		result = append(result, Profile{ID: num(1), Name: fields[2], Width: int(num(3)), Height: int(num(4)), Passes: int(num(5)), Version: 1, MinimumFullMS: num(6)})
	}
	return result
}

func All() []Profile { return append([]Profile(nil), profiles...) }

func Lookup(id uint32) (Profile, bool) {
	for _, p := range profiles {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}

func Named(name string) (Profile, bool) {
	for _, p := range profiles {
		if p.Name == name {
			return p, true
		}
	}
	return Profile{}, false
}
