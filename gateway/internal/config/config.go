// internal/config/config.go — Leitura e validação do arquivo de configuração YAML
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// ---------------------------------------------------------------------------
// Estruturas de configuração
// ---------------------------------------------------------------------------

// Config é a struct raiz mapeada do config.yaml
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Redis    RedisConfig    `yaml:"redis"`
	Postgres PostgresConfig `yaml:"postgres"`
	Rules    RulesConfig    `yaml:"rules"`
	Gateway  GatewayConfig  `yaml:"gateway"`
}

// ServerConfig configura o servidor HTTP Go
type ServerConfig struct {
	Port int `yaml:"port"` // default: 8080
}

// RedisConfig configura a conexão com Redis
type RedisConfig struct {
	Addr     string        `yaml:"addr"`     // ex: "redis:6379"
	Password string        `yaml:"password"` // vazio se sem autenticação
	DB       int           `yaml:"db"`       // default: 0
	PoolSize int           `yaml:"pool_size"`
	Timeout  time.Duration `yaml:"timeout"`
}

// PostgresConfig configura a conexão com PostgreSQL
type PostgresConfig struct {
	DSN         string `yaml:"dsn"`          // ex: "postgres://user:pass@host/db"
	MaxOpenConn int    `yaml:"max_open_conn"` // default: 10
	MaxIdleConn int    `yaml:"max_idle_conn"` // default: 5
}

// RulesConfig aponta para o arquivo de regras
type RulesConfig struct {
	FilePath    string        `yaml:"file_path"`    // ex: "rules.yaml"
	ReloadEvery time.Duration `yaml:"reload_every"` // ex: "30s"
}

// GatewayConfig define comportamentos globais do gateway
type GatewayConfig struct {
	// FailMode: o que fazer quando o backend Go está indisponível
	// Valores: "open" (deixa passar) | "closed" (bloqueia)
	FailMode string `yaml:"fail_mode"`

	// DecisionCacheTTL: tempo de cache da decisão por IP no Lua shared dict
	DecisionCacheTTL time.Duration `yaml:"decision_cache_ttl"`

	// ChallengeTTL: tempo de validade do token de desafio no Redis
	ChallengeTTL time.Duration `yaml:"challenge_ttl"`

	// SessionTTL: tempo de validade do cookie de acesso após desafio aprovado
	SessionTTL time.Duration `yaml:"session_ttl"`

	// MaxChallengeAttempts: tentativas antes de bloquear permanentemente
	MaxChallengeAttempts int `yaml:"max_challenge_attempts"`

	// BlocklistSync: intervalo de sincronização da blocklist com Postgres
	BlocklistSync time.Duration `yaml:"blocklist_sync"`
}

// ---------------------------------------------------------------------------
// Função principal de carregamento
// ---------------------------------------------------------------------------

// Load lê o arquivo YAML em filePath, substitui variáveis de ambiente
// e retorna um *Config validado.
func Load(filePath string) (*Config, error) {
	// TODO: expandir variáveis de ambiente no arquivo YAML antes de parsear
	// ex: ${REDIS_ADDR} → os.Getenv("REDIS_ADDR")
	//
	// Exemplo com os.ExpandEnv:
	// raw, err := os.ReadFile(filePath)
	// expanded := os.ExpandEnv(string(raw))
	// err = yaml.Unmarshal([]byte(expanded), &cfg)

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("config: leitura de %q: %w", filePath, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("config: parse YAML: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: validação: %w", err)
	}

	cfg.applyDefaults()

	return &cfg, nil
}

// ---------------------------------------------------------------------------
// Validação
// ---------------------------------------------------------------------------

// validate verifica campos obrigatórios e valores inválidos.
func (c *Config) validate() error {
	// TODO: validar c.Redis.Addr não vazio
	// TODO: validar c.Postgres.DSN não vazio
	// TODO: validar c.Rules.FilePath existe em disco
	// TODO: validar c.Gateway.FailMode é "open" ou "closed"
	// TODO: retornar erro descritivo com o nome do campo inválido
	return nil // skeleton: sem validação implementada
}

// ---------------------------------------------------------------------------
// Defaults
// ---------------------------------------------------------------------------

// applyDefaults preenche campos com zero-value com valores sensatos.
func (c *Config) applyDefaults() {
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Redis.PoolSize == 0 {
		c.Redis.PoolSize = 10
	}
	if c.Redis.Timeout == 0 {
		c.Redis.Timeout = 3 * time.Second
	}
	if c.Postgres.MaxOpenConn == 0 {
		c.Postgres.MaxOpenConn = 10
	}
	if c.Postgres.MaxIdleConn == 0 {
		c.Postgres.MaxIdleConn = 5
	}
	if c.Gateway.FailMode == "" {
		c.Gateway.FailMode = "open"
	}
	if c.Gateway.DecisionCacheTTL == 0 {
		c.Gateway.DecisionCacheTTL = 60 * time.Second
	}
	if c.Gateway.ChallengeTTL == 0 {
		c.Gateway.ChallengeTTL = 5 * time.Minute
	}
	if c.Gateway.SessionTTL == 0 {
		c.Gateway.SessionTTL = 1 * time.Hour
	}
	if c.Gateway.MaxChallengeAttempts == 0 {
		c.Gateway.MaxChallengeAttempts = 3
	}
	if c.Gateway.BlocklistSync == 0 {
		c.Gateway.BlocklistSync = 5 * time.Minute
	}
}
