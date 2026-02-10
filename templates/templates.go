package templates

import (
	"fmt"
	"text/template"

	"github.com/Masterminds/sprig"
	"github.com/okunix/golinks"
)

func anyTemplate(templateName string) *template.Template {
	return template.Must(
		template.New("layout.html").
			Funcs(sprig.FuncMap()).
			ParseFS(
				golinks.TemplatesFS,
				fmt.Sprintf("templates/%s.html", templateName),
				"templates/layout.html",
			),
	)
}

var (
	Index = anyTemplate("index")
)
