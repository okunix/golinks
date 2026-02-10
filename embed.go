package golinks

import (
	"embed"
)

//go:embed templates/*.html
var TemplatesFS embed.FS

//go:embed schema.sql
var SqlSchema string

//go:embed static/*
var StaticFS embed.FS
