// internal/fingerprint/analyzer.go — Análise de fingerprint multi-camada
// Combina sinais passivos (TLS/JA3, headers) e ativos (browser JS challenge)
// para produzir um score de risco e features para o motor de regras
package fingerprint

import "context"

// ---------------------------------------------------------------------------
// Tipos de entrada
// ---------------------------------------------------------------------------

// Input contém todos os sinais brutos coletados pelo Nginx/Lua e pelo browser
type Input struct {
	// ── Sinais passivos (coletados pelo Nginx sem interação do browser) ──────

	// IP de origem
	IP string

	// JA3 hash calculado a partir do ClientHello TLS
	// Formato: md5(SSLVersion,Ciphers,Extensions,EllipticCurves,EllipticCurvePointFormats)
	JA3Hash string

	// User-Agent bruto do header HTTP
	UserAgent string

	// Ordem dos headers HTTP (fingerprint de implementação do cliente)
	HeadersOrder []string

	// Accept-Language e Accept-Encoding (detectam inconsistências)
	AcceptLang string
	AcceptEnc  string

	// ASN do IP (lookup feito antes da análise)
	ASN int

	// ── Sinais ativos (coletados via desafio JS no browser) ──────────────────

	// Hash do WebGL renderer (detecta VMs, headless browsers)
	WebGLHash string

	// Hash do canvas fingerprint (detecta modificações de anti-fingerprint)
	CanvasHash string

	// Lista de fontes detectadas pelo browser
	FontsList []string

	// Resolução de tela
	ScreenRes string

	// Fuso horário do browser
	Timezone string

	// Entropia de movimentos do mouse (0 = bot, >threshold = humano)
	MouseEntropy float64

	// Tempo para completar o desafio em milissegundos
	TimingMs int64

	// Resposta ao nonce do desafio (prova de trabalho leve)
	NonceResponse string
}

// ---------------------------------------------------------------------------
// Tipos de saída
// ---------------------------------------------------------------------------

// Analysis é o resultado da análise de fingerprint
type Analysis struct {
	// Score de risco: 0.0 (legítimo) a 100.0 (bot/malicioso)
	RiskScore float64

	// Features extraídas para uso pelo motor de regras
	Features Features

	// Sinais individuais que contribuíram para o score
	Signals []Signal
}

// Features são os campos estruturados que o motor de regras usa nas condições
type Features struct {
	// JA3 hash normalizado
	JA3Normalized string

	// true se o JA3 estiver em lista de bots conhecidos
	JA3IsKnownBot bool

	// true se o User-Agent for inconsistente com o JA3 (ex: Chrome UA + Firefox JA3)
	UAJAMismatch bool

	// true se o IP pertencer a um ASN de datacenter/proxy/VPN conhecido
	IsDatacenterASN bool

	// true se o browser passou no teste de humanidade do desafio JS
	PassedChallenge bool

	// Entropia do mouse (0.0 = automação, 1.0 = movimento humano)
	NormalizedMouseEntropy float64

	// true se o browser for headless (detectado via WebGL/Canvas/timing)
	IsHeadless bool

	// Categoria do User-Agent: "browser" | "bot" | "crawler" | "unknown"
	UACategory string
}

// Signal representa um único sinal de detecção com seu peso no score
type Signal struct {
	Name   string  // ex: "ja3_known_bot", "mouse_entropy_zero"
	Weight float64 // peso positivo = risco, negativo = confiança
	Detail string  // informação adicional para logging
}

// ---------------------------------------------------------------------------
// Interface pública
// ---------------------------------------------------------------------------

// Analyzer é a interface do analisador de fingerprint.
// Permite substituir a implementação em testes.
type Analyzer interface {
	Analyze(ctx context.Context, input Input) (*Analysis, error)
}

// DefaultAnalyzer é a implementação principal.
type DefaultAnalyzer struct {
	// TODO: injetar cliente de lookup de JA3 (lista de hashes de bots)
	// TODO: injetar cliente de lookup de ASN (MaxMind GeoIP ou similar)
	// knownBotJA3 map[string]bool
	// asnLookup   ASNLookup
}

// NewDefaultAnalyzer constrói o analisador com suas dependências.
func NewDefaultAnalyzer() *DefaultAnalyzer {
	return &DefaultAnalyzer{}
}

// Analyze executa a análise completa e retorna um *Analysis com score e features.
func (a *DefaultAnalyzer) Analyze(ctx context.Context, input Input) (*Analysis, error) {
	var signals []Signal
	var score float64

	// ── Análise JA3 ──────────────────────────────────────────────────────────
	ja3Signal := a.analyzeJA3(input.JA3Hash)
	signals = append(signals, ja3Signal...)

	// ── Análise de User-Agent ────────────────────────────────────────────────
	uaSignals := a.analyzeUserAgent(input.UserAgent)
	signals = append(signals, uaSignals...)

	// ── Análise de ASN ───────────────────────────────────────────────────────
	asnSignals := a.analyzeASN(input.IP, input.ASN)
	signals = append(signals, asnSignals...)

	// ── Análise de comportamento (sinais ativos) ─────────────────────────────
	behaviorSignals := a.analyzeBehavior(input)
	signals = append(signals, behaviorSignals...)

	// ── Cálculo do score final ───────────────────────────────────────────────
	for _, s := range signals {
		score += s.Weight
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	// ── Extrair features para o motor de regras ──────────────────────────────
	features := a.extractFeatures(input, signals)

	return &Analysis{
		RiskScore: score,
		Features:  features,
		Signals:   signals,
	}, nil
}

// ---------------------------------------------------------------------------
// Métodos de análise por camada (todos são skeletons)
// ---------------------------------------------------------------------------

// analyzeJA3 verifica o hash JA3 contra listas de bots conhecidos e heurísticas.
func (a *DefaultAnalyzer) analyzeJA3(ja3Hash string) []Signal {
	// TODO: consultar lista de JA3 hashes de bots (curl, scrapy, go-http, etc.)
	// TODO: verificar se cipher suites estão em ordem canônica de browser real
	// TODO: detectar JA3 "genérico" (ex: TLS 1.0 com ciphers mínimos = ferramenta simples)
	// Retorno: slice de Signal com Weight > 0 para risco, < 0 para confiança
	return nil
}

// analyzeUserAgent analisa o User-Agent para detectar inconsistências.
func (a *DefaultAnalyzer) analyzeUserAgent(ua string) []Signal {
	// TODO: parsear UA com biblioteca ua-parser-go
	// TODO: detectar UAs de headless: "HeadlessChrome", "PhantomJS", "Selenium"
	// TODO: detectar inconsistências UA × JA3 (ex: Chrome 120 UA + JA3 de curl)
	// TODO: verificar se versão do Chrome/Firefox no UA existe realmente
	return nil
}

// analyzeASN verifica se o IP pertence a datacenter, proxy ou VPN.
func (a *DefaultAnalyzer) analyzeASN(ip string, asn int) []Signal {
	// TODO: lookup ASN via MaxMind GeoLite2 ou ip-api.com
	// TODO: verificar ASN em lista de datacenters (AWS, GCP, Azure, OVH, etc.)
	// TODO: verificar ASN em lista de VPN/proxy conhecidos
	// TODO: verificar IP em blocklists públicas (AbuseIPDB, Spamhaus)
	return nil
}

// analyzeBehavior analisa sinais comportamentais do desafio JS.
func (a *DefaultAnalyzer) analyzeBehavior(input Input) []Signal {
	// TODO: verificar MouseEntropy (< threshold → automação)
	// TODO: verificar TimingMs (< 100ms → bot; > 60000ms → suspeito)
	// TODO: verificar WebGLHash contra lista de headless browsers
	// TODO: verificar CanvasHash contra fingerprints de VMs conhecidas
	// TODO: verificar NonceResponse (prova de trabalho)
	return nil
}

// extractFeatures converte os signals em Features estruturadas para o engine.
func (a *DefaultAnalyzer) extractFeatures(input Input, signals []Signal) Features {
	// TODO: iterar sobre signals e preencher campos de Features
	// TODO: definir IsHeadless se combinação de WebGL + Canvas + timing indicar headless
	// TODO: definir UACategory via parsing do UA
	return Features{}
}
