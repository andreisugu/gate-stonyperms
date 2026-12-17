// Package web embeds the StonyPermsWeb static UI assets served by Gate.
package web

import "embed"

// FS holds the embedded static web application files.
//
//go:embed index.html styles.css app.js demo-data.js wiki-data.js favicon.svg
//go:embed assets/gem-gate.svg assets/gem-java.svg assets/gem-pumpkin.svg
var FS embed.FS
