// internal/api/handlers.go — Handlers HTTP do Go backend
// Recebe requisições do Nginx via ngx.location.capture e responde com decisões
package api

import (
	"encoding/json"
	"log"
	"net/http"

	"gateway/internal/config"
	"gateway/internal/fingerprint"
	"gateway/internal/rules"
	"gateway/internal/storage"
)

// ---------------------------------------------------------------------------
// Tipos de entrada e saída
// ---------------------------------------------------------------------------

// EvaluateRequest é o payload enviado pelo Lua (access.lua → /api/evaluate)
type EvaluateRequest struct {
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
	JA3Hash   string `json:"ja3_hash"`
	Method    string `json:"method"`
	URI       string `json:"uri"`
	Referer   string `json:"referer"`
	// TODO: adicionar campos extras de fingerprinting passivo
	// HeadersOrder  []string `json:"headers_order"`
	// CipherSuites  []uint16 `json:"cipher_suites"`
	// AcceptLang    string   `json:"accept_lang"`
}

// EvaluateResponse é devolvido ao Lua com a decisão final
type EvaluateResponse struct {
	Decision string  `json:"decision"` // "ALLOW" | "CHALLENGE" | "BLOCK"
	Score    float64 `json:"score"`    // 0.0 a 100.0 (risco acumulado)
	Reason   string  `json:"reason"`   // motivo legível para logging
}

// VerifyRequest é o payload enviado pelo browser após desafio JS
type VerifyRequest struct {
	ChallengeToken string `json:"challenge_token"`
	WebGLHash      string `json:"webgl_hash"`
	CanvasHash     string `json:"canvas_hash"`
	FontsList      string `json:"fonts_list"`
	ScreenRes      string `json:"screen_res"`
	Timezone       string `json:"timezone"`
	MouseEntropy   float64 `json:"mouse_entropy"`
	TimingMs       int64   `json:"timing_ms"`
	Nonce          string  `json:"nonce"` // challenge nonce recalculado
}

// VerifyResponse responde ao browser após validação
type VerifyResponse struct {
	Status string `json:"status"` // "ok" | "failed"
	Reason string `json:"reason,omitempty"`
}

// ---------------------------------------------------------------------------
// Handler — dependências injetadas
// ---------------------------------------------------------------------------

// HandlerDeps agrupa as dependências dos handlers (injeção de dependência)
type HandlerDeps struct {
	Config      *config.Config
	RedisClient *storage.RedisClient
	PgClient    *storage.PostgresClient
	RulesEngine *rules.Engine
}

// Handler é o objeto principal que agrupa todos os handlers HTTP
type Handler struct {
	deps HandlerDeps
}

// NewHandler constrói um Handler com as dependências fornecidas.
func NewHandler(deps HandlerDeps) *Handler {
	return &Handler{deps: deps}
}

// RegisterRoutes registra todas as rotas no mux fornecido.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/evaluate", h.Evaluate)
	mux.HandleFunc("/api/verify",   h.Verify)
	mux.HandleFunc("/api/health",   h.Health)
	// TODO: mux.HandleFunc("/api/admin/blocklist", h.AdminBlocklist)
	// TODO: mux.HandleFunc("/api/admin/rules/reload", h.AdminReloadRules)
}

// ---------------------------------------------------------------------------
// POST /api/evaluate — Avalia requisição e retorna decisão
// ---------------------------------------------------------------------------

// Evaluate recebe metadados da requisição do Lua e retorna ALLOW/CHALLENGE/BLOCK.
func (h *Handler) Evaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Decodificar payload
	var req EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// 2. Verificar IP na blocklist do Postgres (cache Redis)
	// TODO: blocked, err := h.deps.RedisClient.IsBlocked(r.Context(), req.IP)
	// if err != nil { log.Printf("redis blocklist check error: %v", err) }
	// if blocked { respond(w, EvaluateResponse{Decision: "BLOCK", Reason: "ip_blocklist"}) ; return }

	// 3. Executar análise de fingerprint
	// TODO: analysis, err := fingerprint.Analyze(fingerprint.Input{ ... })
	_ = fingerprint.Input{} // referência para evitar import não utilizado

	// 4. Executar motor de regras com o resultado do fingerprint
	// TODO: decision, err := h.deps.RulesEngine.Evaluate(r.Context(), rules.EvalInput{ ... })

	// 5. Logar decisão no Postgres de forma assíncrona
	// TODO: go h.deps.PgClient.LogDecision(ctx, storage.DecisionLog{ ... })

	// Skeleton: retorna ALLOW para tudo enquanto não implementado
	resp := EvaluateResponse{
		Decision: "ALLOW",
		Score:    0,
		Reason:   "not implemented — skeleton mode",
	}

	log.Printf("[evaluate] ip=%s ua=%q ja3=%q → %s", req.IP, req.UserAgent, req.JA3Hash, resp.Decision)
	respondJSON(w, http.StatusOK, resp)
}

// ---------------------------------------------------------------------------
// POST /api/verify — Valida resposta do desafio JS
// ---------------------------------------------------------------------------

// Verify valida o payload enviado pelo browser após completar o desafio.
func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// TODO: buscar sessão de desafio no Redis pelo req.ChallengeToken
	// TODO: verificar IP da sessão contra r.RemoteAddr
	// TODO: analisar fingerprint do browser (WebGL, Canvas, timing, etc.)
	// TODO: calcular score e decidir ALLOW ou BLOCK
	// TODO: se aprovado → emitir cookie de acesso válido
	// TODO: registrar resultado no Postgres

	// Skeleton
	respondJSON(w, http.StatusOK, VerifyResponse{Status: "ok"})
}

// ---------------------------------------------------------------------------
// GET /api/health — Health check
// ---------------------------------------------------------------------------

// Health retorna o status do serviço e suas dependências.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	// TODO: verificar conectividade com Redis e Postgres
	// TODO: retornar status degraded se alguma dependência estiver inacessível
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ---------------------------------------------------------------------------
// Helper: resposta JSON
// ---------------------------------------------------------------------------

func respondJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("[api] erro ao serializar resposta: %v", err)
	}
}
