package renderer

import (
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"path/filepath"
	"time"
)

var logger *slog.Logger

type NoSuchTemplateError struct {
	name string
}

func (e *NoSuchTemplateError) Error() string {
	return fmt.Sprintf("template '%s' doesn't exist", e.name)
}

type Renderer struct {
	funcs          template.FuncMap
	templates      map[string]*template.Template
	defaultData    map[string]any
	templateFS     fs.FS
	templateSuffix string
}

func New(log *slog.Logger, templateFS fs.FS, templateSuffix string, defaultData map[string]any) (*Renderer, error) {
	if log == nil {
		log = slog.Default().With(
			slog.String("package", "renderer"),
		)
	}
	*logger = *log

	r := &Renderer{
		defaultData:    defaultData,
		templates:      make(map[string]*template.Template),
		templateFS:     templateFS,
		templateSuffix: templateSuffix,
	}

	r.funcs = template.FuncMap{
		"isAfter": func(checkAfter, base time.Time) bool {
			return checkAfter.After(base)
		},
	}

	err := r.initTemplates(templateFS)
	if err != nil {
		return nil, err
	}

	return r, nil
}

func (r *Renderer) initTemplates(templateFS fs.FS) error {
	templateSuffix := r.templateSuffix
	baseTemplateName := filepath.Join("base" + templateSuffix)
	partials, err := fs.Glob(templateFS, filepath.Join("partials", "*"+templateSuffix))
	if err != nil {
		return err
	}

	if len(partials) == 0 {
		logger.Warn("No partials found")
	}

	baseFiles := append([]string{baseTemplateName}, partials...)

	foundLayoutFiles, err := fs.Glob(templateFS, filepath.Join("layouts", "*"+templateSuffix))
	if err != nil {
		return err
	}

	if len(foundLayoutFiles) == 0 {
		logger.Warn("No layouts found")
	}

	logger.Debug("Parsing base template", slog.String("base_template", baseTemplateName), "baseFiles", baseFiles)
	baseTemplate, err := template.New(baseTemplateName).Funcs(r.funcs).ParseFS(templateFS, baseFiles...)
	if err != nil {
		return err
	}

	for _, layoutFile := range foundLayoutFiles {
		layoutName := filepath.Base(layoutFile)
		logger.Debug("Parsing layout", slog.String("template", layoutName))

		templ, err := baseTemplate.Clone()
		if err != nil {
			return err
		}
		templ, err = templ.ParseFS(templateFS, layoutFile)
		if err != nil {
			return err
		}

		r.templates[layoutName] = templ
	}

	return nil
}

func (r *Renderer) Render(w http.ResponseWriter, templateName string, data map[string]any) error {
	combinedData := maps.Clone(r.defaultData)
	templateName = templateName + r.templateSuffix

	maps.Copy(combinedData, data)

	t, ok := r.templates[templateName]
	if !ok {
		return new(NoSuchTemplateError{name: templateName})
	}

	return t.Execute(w, combinedData)
}
