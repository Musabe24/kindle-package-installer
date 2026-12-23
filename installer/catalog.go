package main

// Locally reviewed package profiles define trust and install destinations.
type profile struct {
	ID, Name, Repository, Extension string
	Required                        []string
	Probe                           func(string) error
}

var packages = []profile{{
	ID:         "kindle-manga-reader",
	Name:       "Manga Reader",
	Repository: "Musabe24/kindle-manga-reader",
	Extension:  "kindlemanga",
	Required: []string{
		"runtime/manga-reader", "runtime/hakuneko", "runtime/libpdfium.so",
		"runtime/compat/ld-linux-armhf.so.3", "runtime/hakuneko-service/server.mjs",
		"runtime/hakuneko-service/connectors.json", "runtime/hakuneko-service/runtime/node",
		"runtime/hakuneko-service/runtime/ld-linux-armhf.so.3",
	},
	Probe: probeMangaReader,
}}

var basicFiles = []string{"config.xml", "menu.json", "start.sh"}

func lookup(id string) (profile, bool) {
	for _, p := range packages {
		if p.ID == id {
			return p, true
		}
	}
	return profile{}, false
}

func (p profile) stem(v string) string { return p.ID + "-v" + v + "-" + targetID }
