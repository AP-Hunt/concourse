package templatehelpers

import (
	"github.com/concourse/concourse/atc"
	"github.com/concourse/concourse/fly/commands/internal/flaghelpers"
)

type PklTemplateWithParams struct {
	YamlTemplateWithParams
}

func NewPklTemplateWithParams(
	filePath atc.PathFlag,
	templateVariablesFiles []atc.PathFlag,
	templateVariables []flaghelpers.VariablePairFlag,
	yamlTemplateVariables []flaghelpers.YAMLVariablePairFlag,
	instanceVars atc.InstanceVars,
) TemplateWithParams {
	return PklTemplateWithParams{
		YamlTemplateWithParams: YamlTemplateWithParams{
			filePath:               filePath,
			templateVariablesFiles: templateVariablesFiles,
			templateVariables:      templateVariables,
			yamlTemplateVariables:  yamlTemplateVariables,
			instanceVars:           instanceVars,
		},
	}
}
func (pklTemplate PklTemplateWithParams) Evaluate(strict bool) ([]byte, error) {
	return nil, nil
}
