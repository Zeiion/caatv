package ui

import "embed"

//go:embed static/*
//go:embed static/assets/*
//go:embed static/downloads/*
var Files embed.FS
