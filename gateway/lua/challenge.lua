-- =============================================================================
-- lua/challenge.lua — Valida a resposta do desafio JS enviada pelo browser
-- Chamado por: POST /api/verify (via Go backend) ou diretamente pelo Nginx
-- =============================================================================

local cjson   = require "cjson.safe"
local redis   = require "resty.redis"

-- ---------------------------------------------------------------------------
-- Leitura e validação do token de sessão do desafio
-- ---------------------------------------------------------------------------
local function extract_challenge_token()
    -- TODO: ler cookie "gw_challenge" ou header "X-Challenge-Token"
    -- Retorno esperado: string token | nil
    --
    -- Exemplo:
    -- local cookie_str = ngx.var.http_cookie or ""
    -- local token = cookie_str:match("gw_challenge=([^;]+)")
    -- return token
    return nil
end

-- ---------------------------------------------------------------------------
-- Verificação do token no Redis
-- ---------------------------------------------------------------------------
local function verify_token_in_redis(token)
    -- TODO: conectar ao Redis e buscar a chave "challenge:<token>"
    -- Retorno esperado: { session_ip, issued_at, attempts } | nil
    --
    -- Exemplo:
    -- local red = redis:new()
    -- red:connect("redis", 6379)
    -- local val, err = red:get("challenge:" .. token)
    -- if val == ngx.null or not val then return nil end
    -- return cjson.decode(val)
    return nil
end

-- ---------------------------------------------------------------------------
-- Validação da resposta do desafio JS (fingerprint enviado pelo browser)
-- ---------------------------------------------------------------------------
local function validate_fingerprint_response(session, fingerprint_payload)
    -- TODO: verificar campos obrigatórios do payload:
    --   webgl_hash, canvas_hash, fonts_list, screen_res, timezone,
    --   mouse_entropy, timing_ms, challenge_nonce_response
    --
    -- TODO: comparar IP do session com ngx.var.remote_addr (anti-token-sharing)
    --
    -- TODO: calcular score do fingerprint (heurísticas):
    --   - WebGL hash em lista de bots conhecidos → penalidade
    --   - Timing irreal (< 50ms) → penalidade
    --   - Mouse entropy zero → penalidade
    --   - Nonce correto → bônus
    --
    -- Retorno esperado: { passed=true|false, score=0..100, reason="" }
    return { passed = false, score = 0, reason = "not implemented" }
end

-- ---------------------------------------------------------------------------
-- Emissão do cookie de acesso válido (após desafio aprovado)
-- ---------------------------------------------------------------------------
local function issue_access_cookie(ip)
    -- TODO: gerar token de acesso UUID/random
    -- TODO: armazenar em Redis: "access:<token>" → { ip, issued_at, expires_at }
    -- TODO: setar cookie "gw_access" com HttpOnly; Secure; SameSite=Lax
    -- TODO: retornar o token para logging
    return nil
end

-- ---------------------------------------------------------------------------
-- Entry point — executado quando o browser POST /api/verify
-- ---------------------------------------------------------------------------

-- 1. Extrair corpo da requisição
ngx.req.read_body()
local body_str  = ngx.req.get_body_data()
local payload   = body_str and cjson.decode(body_str) or {}

-- 2. Extrair e verificar token
local token = extract_challenge_token()
if not token then
    ngx.status = ngx.HTTP_BAD_REQUEST
    ngx.say(cjson.encode({ error = "missing challenge token" }))
    ngx.exit(ngx.HTTP_BAD_REQUEST)
end

-- 3. Buscar sessão de desafio no Redis
local session = verify_token_in_redis(token)
if not session then
    ngx.status = ngx.HTTP_UNAUTHORIZED
    ngx.say(cjson.encode({ error = "invalid or expired token" }))
    ngx.exit(ngx.HTTP_UNAUTHORIZED)
end

-- 4. Validar fingerprint do browser
local result = validate_fingerprint_response(session, payload)

if result.passed then
    -- 5a. Emitir cookie de acesso e redirecionar ao destino original
    local access_token = issue_access_cookie(ngx.var.remote_addr)
    -- TODO: redirecionar para session.original_uri
    ngx.say(cjson.encode({ status = "ok", token = access_token }))
else
    -- 5b. Incrementar tentativas; após N falhas → BLOCK permanente
    -- TODO: red:hincrby("challenge:" .. token, "attempts", 1)
    -- TODO: se attempts > max_attempts → chamar block.lua
    ngx.status = ngx.HTTP_FORBIDDEN
    ngx.say(cjson.encode({ status = "failed", reason = result.reason }))
end
