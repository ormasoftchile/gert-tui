package main

import "embed"

// RunbookFS embeds all runbook YAML files.
//
//go:embed runbooks/*.yaml runbooks/*.yml
var RunbookFS embed.FS
