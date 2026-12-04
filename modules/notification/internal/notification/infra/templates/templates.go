package templates

import (
	"embed"
	"fmt"
	"html/template"
	"strings"
)

type Kind string

const (
	Welcome          Kind = "welcome"
	RoleGranted      Kind = "role_granted"
	GroupMemberAdded Kind = "group_member_added"
	MovieRecommended Kind = "movie_recommended"
)

type Data map[string]any

//go:embed html/*.html
var files embed.FS

var kinds = map[Kind]bool{
	Welcome:          true,
	RoleGranted:      true,
	GroupMemberAdded: true,
	MovieRecommended: true,
}

func Render(kind Kind, data Data) (subject, body string, err error) {
	if !kinds[kind] {
		return "", "", fmt.Errorf("unknown template %q", kind)
	}
	parsed, err := template.New(string(kind)).ParseFS(files, "html/"+string(kind)+".html")
	if err != nil {
		return "", "", fmt.Errorf("parse template %q: %w", kind, err)
	}
	var subjectBuilder, bodyBuilder strings.Builder
	if err = parsed.ExecuteTemplate(&subjectBuilder, "subject", data); err != nil {
		return "", "", fmt.Errorf("render subject %q: %w", kind, err)
	}
	if err = parsed.ExecuteTemplate(&bodyBuilder, "body", data); err != nil {
		return "", "", fmt.Errorf("render body %q: %w", kind, err)
	}
	return strings.TrimSpace(subjectBuilder.String()), strings.TrimSpace(bodyBuilder.String()), nil
}
