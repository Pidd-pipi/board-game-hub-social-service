package config

import "strings"

func split(s, sep string) []string { return strings.Split(s, sep) }

func trimSpace(s string) string { return strings.TrimSpace(s) }
