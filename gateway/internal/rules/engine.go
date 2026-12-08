// internal/rules/engine.go — Motor de regras YAML-driven
// Avalia um conjunto de regras ordenadas por prioridade contra
// os dados de fingerprint e retorna uma decisão final
package rules

import (
	"context"
	"fmt"
	"os"

	"gateway/internal/config"
	"gateway/internal/fingerprint"

	"gopkg.in/yaml.v3"
)

// ---------------------------------------------------------------------------
// Estruturas do arquivo rules.yaml
// ---------------------------------------------------------------------------

// RuleFile é a struct raiz mapeada do rules.yaml
type RuleFile struct {
	Version string `yaml:"version"`
	Rules   []Rule `yaml:"rules"`
}

// Rule representa uma regra individual de avaliação
type Rule struct {
	// Identificador único da regra (usado em logs)
	ID string `yaml:"id"`

	// Descrição legível por humanos
	Description string `yaml:"description"`

	// Tipo de regra: "ip_asn" | "fingerprint" | "behavior" | "composite"
	Type string `yaml:"type"`

	// Prioridade: regras com maior prioridade são avaliadas primeiro
	Priority int `yaml:"priority"`

	// Condições que devem ser satisfeitas (AND entre campos)
	Conditions []Condition `yaml:"conditions"`

	// Ação a tomar quando todas as condições são satisfeitas
	Action Action `yaml:"action"`

	// Habilitado/desabilitado sem remover a regra
	Enabled bool `yaml:"enabled"`
}

// Condition é uma condição individual de avaliação
type Condition struct {
	// Campo do fingerprint.Features a avaliar
	// ex: "JA3IsKnownBot", "RiskScore", "IsDatacenterASN", "MouseEntropy"
	Field string `yaml:"field"`

	// Operador: "eq" | "neq" | "gt" | "lt" | "gte" | "lte" | "in" | "not_in" | "contains"
	Op string `yaml:"op"`

	// Valor a comparar (string, number ou lista dependendo do Op)
	Value any `yaml:"value"`
}

// Action define o que fazer quando uma regra dispara
type Action struct {
	// Decision: "ALLOW" | "CHALLENGE" | "BLOCK"
	Decision string `yaml:"decision"`

	// ScoreDelta: ajuste de score quando a regra dispara (pode ser negativo = reduz risco)
	ScoreDelta float64 `yaml:"score_delta"`

	// Reason: mensagem de log quando a regra dispara
	Reason string `yaml:"reason"`

	// Tags: labels para métricas/dashboards
	Tags []string `yaml:"tags"`
}

// ---------------------------------------------------------------------------
// Tipos de entrada e saída do motor
// ---------------------------------------------------------------------------

// EvalInput agrupa os dados disponíveis para avaliação das regras
type EvalInput struct {
	// Resultado do analisador de fingerprint
	Analysis fingerprint.Analysis

	// IP bruto para regras de IP/ASN
	IP string
}

// EvalResult é o resultado final da avaliação
type EvalResult struct {
	// Decisão final após todas as regras
	Decision string

	// Score final acumulado
	FinalScore float64

	// Regra que tomou a decisão final
	MatchedRuleID string

	// Razão legível
	Reason string
}

// ---------------------------------------------------------------------------
// Engine
// ---------------------------------------------------------------------------

// Engine é o motor de avaliação de regras.
type Engine struct {
	rules  []Rule
	cfg    config.RulesConfig
}

// NewEngine carrega as regras do arquivo YAML e constrói o motor.
func NewEngine(cfg config.RulesConfig) (*Engine, error) {
	e := &Engine{cfg: cfg}
	if err := e.loadRules(); err != nil {
		return nil, err
	}
	return e, nil
}

// loadRules lê e parseia o arquivo de regras YAML.
func (e *Engine) loadRules() error {
	raw, err := os.ReadFile(e.cfg.FilePath)
	if err != nil {
		return fmt.Errorf("rules: leitura de %q: %w", e.cfg.FilePath, err)
	}

	var rf RuleFile
	if err := yaml.Unmarshal(raw, &rf); err != nil {
		return fmt.Errorf("rules: parse YAML: %w", err)
	}

	// TODO: validar cada regra (fields existem, operadores válidos, etc.)
	// TODO: ordenar regras por Priority (decrescente)
	e.rules = rf.Rules
	return nil
}

// Reload recarrega as regras do disco (usado em reload periódico ou SIGHUP).
func (e *Engine) Reload() error {
	// TODO: carregar em variável temporária e só substituir se não houver erro
	return e.loadRules()
}

// ---------------------------------------------------------------------------
// Avaliação
// ---------------------------------------------------------------------------

// Evaluate executa todas as regras habilitadas contra o EvalInput
// e retorna a decisão mais severa encontrada.
func (e *Engine) Evaluate(ctx context.Context, input EvalInput) (*EvalResult, error) {
	score := input.Analysis.RiskScore
	result := &EvalResult{
		Decision:   "ALLOW", // default: deixa passar
		FinalScore: score,
		Reason:     "no_rule_matched",
	}

	for _, rule := range e.rules {
		if !rule.Enabled {
			continue
		}

		matched, err := e.evaluateRule(rule, input)
		if err != nil {
			// TODO: logar erro e continuar para a próxima regra
			continue
		}

		if matched {
			score += rule.Action.ScoreDelta

			// TODO: aplicar lógica de merge de decisões
			// Prioridade: BLOCK > CHALLENGE > ALLOW
			// A regra com maior prioridade vence em caso de empate
			result.FinalScore    = score
			result.MatchedRuleID = rule.ID
			result.Reason        = rule.Action.Reason
			result.Decision      = rule.Action.Decision

			// Se BLOCK, encerra imediatamente (decisão mais severa)
			if rule.Action.Decision == "BLOCK" {
				return result, nil
			}
		}
	}

	// Ajuste final baseado em score acumulado
	// TODO: limiares configuráveis no rules.yaml ou config.yaml
	// if score > 80 { result.Decision = "BLOCK" }
	// else if score > 40 { result.Decision = "CHALLENGE" }

	return result, nil
}

// evaluateRule verifica se todas as condições de uma regra são satisfeitas.
func (e *Engine) evaluateRule(rule Rule, input EvalInput) (bool, error) {
	for _, cond := range rule.Conditions {
		matched, err := e.evaluateCondition(cond, input)
		if err != nil {
			return false, fmt.Errorf("regra %q, condição %q: %w", rule.ID, cond.Field, err)
		}
		if !matched {
			return false, nil // AND: qualquer false → regra não disparou
		}
	}
	return true, nil
}

// evaluateCondition avalia uma única condição contra o input.
func (e *Engine) evaluateCondition(cond Condition, input EvalInput) (bool, error) {
	// TODO: extrair o valor do campo cond.Field de input.Analysis.Features
	// usando reflection ou switch-case sobre nomes de campo conhecidos.
	//
	// Exemplo skeleton:
	// switch cond.Field {
	// case "JA3IsKnownBot":
	//     val := input.Analysis.Features.JA3IsKnownBot
	//     return e.applyOp(cond.Op, val, cond.Value)
	// case "RiskScore":
	//     val := input.Analysis.RiskScore
	//     return e.applyOp(cond.Op, val, cond.Value)
	// case "IsDatacenterASN":
	//     val := input.Analysis.Features.IsDatacenterASN
	//     return e.applyOp(cond.Op, val, cond.Value)
	// case "MouseEntropy":
	//     val := input.Analysis.Features.NormalizedMouseEntropy
	//     return e.applyOp(cond.Op, val, cond.Value)
	// default:
	//     return false, fmt.Errorf("campo desconhecido: %q", cond.Field)
	// }
	return false, nil // skeleton
}

// applyOp aplica um operador entre o valor extraído e o valor da condição.
func (e *Engine) applyOp(op string, fieldVal, condVal any) (bool, error) {
	// TODO: implementar operadores:
	// "eq"      → fieldVal == condVal
	// "neq"     → fieldVal != condVal
	// "gt"      → fieldVal > condVal  (numérico)
	// "lt"      → fieldVal < condVal  (numérico)
	// "gte"     → fieldVal >= condVal (numérico)
	// "lte"     → fieldVal <= condVal (numérico)
	// "in"      → condVal é []any e fieldVal está nele
	// "not_in"  → inverso de "in"
	// "contains" → fieldVal (string) contém condVal (string)
	return false, fmt.Errorf("applyOp: not implemented (op=%q)", op)
}
