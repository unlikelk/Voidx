// internal/storage/redis.go — Abstração de acesso ao Redis
// Responsável por: cache de decisões, tokens de desafio, sessões de acesso,
//                  rate-limiting e sincronização de blocklist
package storage

import (
	"context"
	"fmt"
	"time"

	"gateway/internal/config"
)

// ---------------------------------------------------------------------------
// Chaves Redis (convenção de nomenclatura)
// ---------------------------------------------------------------------------
// "decision:<ip>"        → decisão cacheada (ALLOW/CHALLENGE/BLOCK), TTL curto
// "challenge:<token>"    → dados da sessão de desafio JS, TTL médio
// "access:<token>"       → sessão de acesso aprovada, TTL longo (sliding)
// "block:<ip>"           → IP bloqueado permanentemente, sem TTL (ou TTL longo)
// "ratelimit:<ip>:<min>" → contador de requisições por minuto
// "asn:<ip>"             → cache de lookup de ASN

// ---------------------------------------------------------------------------
// Tipos
// ---------------------------------------------------------------------------

// RedisClient encapsula o cliente Redis com métodos de domínio do gateway.
// A implementação real deve usar "github.com/redis/go-redis/v9".
type RedisClient struct {
	// TODO: client *redis.Client
	cfg config.RedisConfig
}

// ChallengeSession é o dado armazenado no Redis para uma sessão de desafio
type ChallengeSession struct {
	IP          string    `json:"ip"`
	OriginalURI string    `json:"original_uri"`
	IssuedAt    time.Time `json:"issued_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Attempts    int       `json:"attempts"`
	Nonce       string    `json:"nonce"` // para prova de trabalho leve
}

// AccessSession é o dado armazenado no Redis para uma sessão de acesso aprovada
type AccessSession struct {
	IP        string    `json:"ip"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Score     float64   `json:"score"` // score no momento da aprovação
}

// ---------------------------------------------------------------------------
// Construtor
// ---------------------------------------------------------------------------

// NewRedisClient cria e verifica a conexão com o Redis.
func NewRedisClient(cfg config.RedisConfig) (*RedisClient, error) {
	// TODO: inicializar go-redis:
	// client := redis.NewClient(&redis.Options{
	//     Addr:     cfg.Addr,
	//     Password: cfg.Password,
	//     DB:       cfg.DB,
	//     PoolSize: cfg.PoolSize,
	// })
	// ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	// defer cancel()
	// if err := client.Ping(ctx).Err(); err != nil {
	//     return nil, fmt.Errorf("redis: ping falhou: %w", err)
	// }
	_ = fmt.Sprintf // evita import não utilizado no skeleton
	return &RedisClient{cfg: cfg}, nil
}

// Close encerra o pool de conexões.
func (r *RedisClient) Close() error {
	// TODO: return r.client.Close()
	return nil
}

// ---------------------------------------------------------------------------
// Cache de decisões
// ---------------------------------------------------------------------------

// GetDecision retorna a decisão cacheada para o IP, ou "" se não existir.
func (r *RedisClient) GetDecision(ctx context.Context, ip string) (string, error) {
	// TODO: r.client.Get(ctx, "decision:"+ip).Result()
	// Retorna "" + redis.Nil quando não há cache (normal)
	return "", nil
}

// SetDecision armazena a decisão para o IP com TTL.
func (r *RedisClient) SetDecision(ctx context.Context, ip, decision string, ttl time.Duration) error {
	// TODO: r.client.Set(ctx, "decision:"+ip, decision, ttl).Err()
	return nil
}

// ---------------------------------------------------------------------------
// Sessões de desafio
// ---------------------------------------------------------------------------

// SetChallengeSession armazena os dados de um novo desafio no Redis.
func (r *RedisClient) SetChallengeSession(ctx context.Context, token string, session ChallengeSession, ttl time.Duration) error {
	// TODO: serializar session para JSON e armazenar com SET ... EX ttl
	return nil
}

// GetChallengeSession recupera os dados de uma sessão de desafio.
func (r *RedisClient) GetChallengeSession(ctx context.Context, token string) (*ChallengeSession, error) {
	// TODO: buscar chave "challenge:<token>" e desserializar
	// Retornar nil, nil quando não encontrado (sem erro — token expirado ou inválido)
	return nil, nil
}

// IncrChallengeAttempts incrementa o contador de tentativas e retorna o novo valor.
func (r *RedisClient) IncrChallengeAttempts(ctx context.Context, token string) (int, error) {
	// TODO: r.client.HIncrBy(ctx, "challenge:"+token, "attempts", 1).Result()
	return 0, nil
}

// DeleteChallengeSession remove a sessão após uso (evitar replay).
func (r *RedisClient) DeleteChallengeSession(ctx context.Context, token string) error {
	// TODO: r.client.Del(ctx, "challenge:"+token).Err()
	return nil
}

// ---------------------------------------------------------------------------
// Sessões de acesso
// ---------------------------------------------------------------------------

// SetAccessSession armazena uma sessão de acesso aprovada.
func (r *RedisClient) SetAccessSession(ctx context.Context, token string, session AccessSession, ttl time.Duration) error {
	// TODO: serializar e armazenar com TTL
	return nil
}

// GetAccessSession recupera e valida uma sessão de acesso.
func (r *RedisClient) GetAccessSession(ctx context.Context, token string) (*AccessSession, error) {
	// TODO: buscar chave "access:<token>"
	return nil, nil
}

// RenewAccessSession renova o TTL da sessão (sliding window).
func (r *RedisClient) RenewAccessSession(ctx context.Context, token string, ttl time.Duration) error {
	// TODO: r.client.Expire(ctx, "access:"+token, ttl).Err()
	return nil
}

// ---------------------------------------------------------------------------
// Blocklist de IPs
// ---------------------------------------------------------------------------

// IsBlocked verifica se um IP está na blocklist Redis.
func (r *RedisClient) IsBlocked(ctx context.Context, ip string) (bool, error) {
	// TODO: r.client.Exists(ctx, "block:"+ip).Result()
	return false, nil
}

// BlockIP adiciona um IP à blocklist com TTL opcional (0 = permanente).
func (r *RedisClient) BlockIP(ctx context.Context, ip string, ttl time.Duration) error {
	// TODO: se ttl == 0, usar SET sem EX (ou com EX muito longo)
	// TODO: se ttl > 0, usar SET com EX
	return nil
}

// UnblockIP remove um IP da blocklist (uso administrativo).
func (r *RedisClient) UnblockIP(ctx context.Context, ip string) error {
	// TODO: r.client.Del(ctx, "block:"+ip).Err()
	return nil
}

// ---------------------------------------------------------------------------
// Rate limiting
// ---------------------------------------------------------------------------

// IncrRateLimit incrementa o contador de requisições por minuto para o IP.
// Retorna o novo valor. Usa INCR + EXPIRE para window fixa de 1 minuto.
func (r *RedisClient) IncrRateLimit(ctx context.Context, ip string) (int64, error) {
	// TODO:
	// key := fmt.Sprintf("ratelimit:%s:%d", ip, time.Now().Unix()/60)
	// pipe := r.client.Pipeline()
	// incr := pipe.Incr(ctx, key)
	// pipe.Expire(ctx, key, 2*time.Minute)
	// _, err := pipe.Exec(ctx)
	// return incr.Val(), err
	return 0, nil
}
