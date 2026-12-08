// internal/storage/postgres.go — Abstração de acesso ao PostgreSQL
// Responsável por: logging assíncrono de decisões, blocklist persistente,
//                  histórico de sessões e métricas de fingerprint
package storage

import (
	"context"
	"time"

	"gateway/internal/config"
)

// ---------------------------------------------------------------------------
// Schema esperado (ver migrations abaixo)
// ---------------------------------------------------------------------------
//
// CREATE TABLE decision_logs (
//     id          BIGSERIAL PRIMARY KEY,
//     created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
//     ip          INET        NOT NULL,
//     ja3_hash    TEXT,
//     user_agent  TEXT,
//     decision    TEXT        NOT NULL,  -- ALLOW | CHALLENGE | BLOCK
//     score       REAL        NOT NULL,
//     reason      TEXT,
//     uri         TEXT,
//     asn         INTEGER
// );
//
// CREATE TABLE blocklist (
//     ip          INET        PRIMARY KEY,
//     reason      TEXT,
//     added_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
//     expires_at  TIMESTAMPTZ           -- NULL = permanente
// );
//
// CREATE TABLE ja3_signatures (
//     ja3_hash    TEXT        PRIMARY KEY,
//     label       TEXT,       -- ex: "curl/7.x", "scrapy", "headless-chrome"
//     is_bot      BOOLEAN     NOT NULL DEFAULT false,
//     added_at    TIMESTAMPTZ NOT NULL DEFAULT now()
// );

// ---------------------------------------------------------------------------
// Tipos
// ---------------------------------------------------------------------------

// DecisionLog representa uma entrada de log de decisão do gateway
type DecisionLog struct {
	IP        string
	JA3Hash   string
	UserAgent string
	Decision  string
	Score     float64
	Reason    string
	URI       string
	ASN       int
	CreatedAt time.Time
}

// BlocklistEntry representa uma entrada da blocklist persistida no Postgres
type BlocklistEntry struct {
	IP        string
	Reason    string
	AddedAt   time.Time
	ExpiresAt *time.Time // nil = permanente
}

// JA3Signature representa um JA3 hash catalogado na base
type JA3Signature struct {
	JA3Hash string
	Label   string
	IsBot   bool
}

// ---------------------------------------------------------------------------
// PostgresClient
// ---------------------------------------------------------------------------

// PostgresClient encapsula o pool de conexões com o PostgreSQL.
// A implementação real deve usar "github.com/jackc/pgx/v5/pgxpool".
type PostgresClient struct {
	// TODO: pool *pgxpool.Pool
	cfg config.PostgresConfig
}

// NewPostgresClient cria e verifica a conexão com o Postgres.
func NewPostgresClient(cfg config.PostgresConfig) (*PostgresClient, error) {
	// TODO:
	// pool, err := pgxpool.New(context.Background(), cfg.DSN)
	// if err != nil { return nil, fmt.Errorf("postgres: conexão falhou: %w", err) }
	// pool.Config().MaxConns = int32(cfg.MaxOpenConn)
	// if err := pool.Ping(context.Background()); err != nil {
	//     return nil, fmt.Errorf("postgres: ping falhou: %w", err)
	// }
	return &PostgresClient{cfg: cfg}, nil
}

// Close encerra o pool de conexões.
func (p *PostgresClient) Close() {
	// TODO: p.pool.Close()
}

// ---------------------------------------------------------------------------
// Migrações
// ---------------------------------------------------------------------------

// Migrate executa as migrações DDL necessárias (idempotente).
func (p *PostgresClient) Migrate() error {
	// TODO: executar CREATE TABLE IF NOT EXISTS para cada tabela
	// TODO: usar embed.FS para carregar arquivos SQL de migrations/
	// TODO: registrar versão de migration em tabela schema_migrations
	//
	// Exemplo simplificado:
	// _, err := p.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS decision_logs (...)`)
	return nil
}

// ---------------------------------------------------------------------------
// Logging de decisões
// ---------------------------------------------------------------------------

// LogDecision persiste uma decisão de forma assíncrona.
// Deve ser chamado via goroutine para não bloquear o handler.
func (p *PostgresClient) LogDecision(ctx context.Context, entry DecisionLog) error {
	// TODO:
	// _, err := p.pool.Exec(ctx, `
	//     INSERT INTO decision_logs
	//         (ip, ja3_hash, user_agent, decision, score, reason, uri, asn)
	//     VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	// `, entry.IP, entry.JA3Hash, entry.UserAgent,
	//    entry.Decision, entry.Score, entry.Reason, entry.URI, entry.ASN)
	// return err
	return nil
}

// ---------------------------------------------------------------------------
// Blocklist persistente
// ---------------------------------------------------------------------------

// AddToBlocklist adiciona um IP à blocklist persistente.
func (p *PostgresClient) AddToBlocklist(ctx context.Context, entry BlocklistEntry) error {
	// TODO:
	// _, err := p.pool.Exec(ctx, `
	//     INSERT INTO blocklist (ip, reason, expires_at)
	//     VALUES ($1, $2, $3)
	//     ON CONFLICT (ip) DO UPDATE
	//         SET reason=$2, expires_at=$3, added_at=now()
	// `, entry.IP, entry.Reason, entry.ExpiresAt)
	return nil
}

// RemoveFromBlocklist remove um IP da blocklist.
func (p *PostgresClient) RemoveFromBlocklist(ctx context.Context, ip string) error {
	// TODO: _, err := p.pool.Exec(ctx, `DELETE FROM blocklist WHERE ip=$1`, ip)
	return nil
}

// GetActiveBlocklist retorna todos os IPs bloqueados ativos (não expirados).
// Usado para sincronizar o cache Redis periodicamente.
func (p *PostgresClient) GetActiveBlocklist(ctx context.Context) ([]BlocklistEntry, error) {
	// TODO:
	// rows, err := p.pool.Query(ctx, `
	//     SELECT ip, reason, added_at, expires_at FROM blocklist
	//     WHERE expires_at IS NULL OR expires_at > now()
	// `)
	// defer rows.Close()
	// ... scan rows ...
	return nil, nil
}

// ---------------------------------------------------------------------------
// Assinaturas JA3
// ---------------------------------------------------------------------------

// GetJA3Signatures retorna todos os JA3 hashes catalogados como bots.
// Deve ser chamado na inicialização e periodicamente (reload).
func (p *PostgresClient) GetJA3Signatures(ctx context.Context) ([]JA3Signature, error) {
	// TODO:
	// rows, err := p.pool.Query(ctx, `
	//     SELECT ja3_hash, label, is_bot FROM ja3_signatures WHERE is_bot=true
	// `)
	return nil, nil
}

// UpsertJA3Signature insere ou atualiza uma assinatura JA3.
func (p *PostgresClient) UpsertJA3Signature(ctx context.Context, sig JA3Signature) error {
	// TODO:
	// _, err := p.pool.Exec(ctx, `
	//     INSERT INTO ja3_signatures (ja3_hash, label, is_bot)
	//     VALUES ($1, $2, $3)
	//     ON CONFLICT (ja3_hash) DO UPDATE SET label=$2, is_bot=$3
	// `, sig.JA3Hash, sig.Label, sig.IsBot)
	return nil
}

// ---------------------------------------------------------------------------
// Métricas e relatórios
// ---------------------------------------------------------------------------

// GetDecisionStats retorna contagem de decisões por tipo nas últimas N horas.
func (p *PostgresClient) GetDecisionStats(ctx context.Context, hours int) (map[string]int64, error) {
	// TODO:
	// rows, err := p.pool.Query(ctx, `
	//     SELECT decision, COUNT(*) FROM decision_logs
	//     WHERE created_at > now() - $1::interval
	//     GROUP BY decision
	// `, fmt.Sprintf("%d hours", hours))
	return nil, nil
}
