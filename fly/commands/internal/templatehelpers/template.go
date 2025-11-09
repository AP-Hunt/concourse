package templatehelpers

type TemplateWithParams interface {
	Evaluate(strict bool) ([]byte, error)
}
