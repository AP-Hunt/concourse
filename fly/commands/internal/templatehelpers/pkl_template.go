package templatehelpers

import (
	"context"

	"github.com/apple/pkl-go/pkl"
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

	evaluator, err := pkl.NewEvaluator(context.Background(), pkl.PreconfiguredOptions)
	if err != nil {
		return nil, err
	}
	defer evaluator.Close()

	config, err := evaluator.EvaluateOutputBytes(context.Background(), pkl.FileSource(string(pklTemplate.filePath)))
	if err != nil {
		return nil, err
	}

	return pklTemplate.evaluateConfig(config, strict)
}
