-- =============================================================================
-- lua/access.lua — Ponto de entrada: avalia cada requisição recebida
-- Executado em: access_by_lua_file no nginx.conf
-- =============================================================================

local redis  = require "resty.redis"
local cjson  = require "cjson.safe"

-- ---------------------------------------------------------------------------
-- Coleta de metadados da requisição
-- ---------------------------------------------------------------------------
local function collect_request_meta()
    -- TODO: extrair todos os campos relevantes para fingerprinting
    -- Campos esperados:
    --   ip, user_agent, ja3_hash, accept_lang, accept_enc,
    --   headers_order, path, method, referer, cookies
    return {
        ip         = ngx.var.remote_addr,
        user_agent = ngx.var.http_user_agent,
        ja3_hash   = ngx.var.http_x_ja3 or "",   -- injetado pelo stream block
        method     = ngx.req.get_method(),
        uri        = ngx.var.request_uri,
        referer    = ngx.var.http_referer or "",
        -- TODO: capturar ordem dos headers HTTP/2 (fingerprinting passivo)
        -- TODO: capturar fingerprint TLS cipher suites do header X-JA3-CIPHERS
    }
end

-- ---------------------------------------------------------------------------
-- Verificação de cache local (lua_shared_dict decision_cache)
-- ---------------------------------------------------------------------------
local function check_local_cache(ip)
    -- TODO: buscar decisão prévia em decision_cache (ngx.shared.decision_cache)
    -- Retorno esperado: "ALLOW" | "CHALLENGE" | "BLOCK" | nil (cache miss)
    return nil
end

-- ---------------------------------------------------------------------------
-- Verificação de blacklist local (lua_shared_dict ip_blacklist)
-- ---------------------------------------------------------------------------
local function check_local_blacklist(ip)
    -- TODO: verificar ip_blacklist (ngx.shared.ip_blacklist)
    -- Retorno esperado: true | false
    return false
end

-- ---------------------------------------------------------------------------
-- Chamada ao Go backend via subrequest interno
-- ---------------------------------------------------------------------------
local function call_go_evaluate(meta)
    -- TODO: serializar meta para JSON
    -- TODO: chamar ngx.location.capture("/api/evaluate", { method=ngx.HTTP_POST, body=json_body })
    -- TODO: deserializar resposta JSON do Go
    -- Retorno esperado: { decision="ALLOW"|"CHALLENGE"|"BLOCK", score=0, reason="" }
    --
    -- Exemplo skeleton:
    -- local body = cjson.encode(meta)
    -- local res  = ngx.location.capture("/api/evaluate", {
    --     method  = ngx.HTTP_POST,
    --     body    = body,
    --     headers = { ["Content-Type"] = "application/json" },
    -- })
    -- if res.status ~= 200 then
    --     return nil, "backend error: " .. res.status
    -- end
    -- return cjson.decode(res.body)
    return nil, "not implemented"
end

-- ---------------------------------------------------------------------------
-- Roteamento baseado na decisão
-- ---------------------------------------------------------------------------
local function route_decision(decision)
    if decision == "BLOCK" then
        -- TODO: chamar lua/block.lua ou responder diretamente
        ngx.exit(ngx.HTTP_FORBIDDEN)

    elseif decision == "CHALLENGE" then
        -- TODO: definir cookie de sessão de desafio
        -- TODO: redirecionar para /static/challenge.html?token=<session_token>
        ngx.redirect("/static/challenge.html", ngx.HTTP_FOUND)

    elseif decision == "ALLOW" then
        -- Nenhuma ação — Nginx encaminha ao origin
        -- TODO: (opcional) setar header X-Gateway-Decision: ALLOW
        return

    else
        -- Decisão desconhecida: fail-open (ou fail-closed conforme config)
        -- TODO: ler policy de fail_mode do config
        ngx.log(ngx.WARN, "[gateway] decisão desconhecida: ", tostring(decision))
    end
end

-- ---------------------------------------------------------------------------
-- Entry point
-- ---------------------------------------------------------------------------
local meta     = collect_request_meta()
local ip       = meta.ip

-- 1. Blacklist local (RAM) — mais rápido
if check_local_blacklist(ip) then
    ngx.exit(ngx.HTTP_FORBIDDEN)
end

-- 2. Cache de decisão local
local cached = check_local_cache(ip)
if cached then
    route_decision(cached)
    return
end

-- 3. Avaliação completa no Go backend
local result, err = call_go_evaluate(meta)
if err then
    -- TODO: tratar erro de acordo com fail_mode (open/closed)
    ngx.log(ngx.ERR, "[gateway] erro ao avaliar: ", err)
    -- Fail-open por padrão no skeleton
    return
end

-- 4. Armazenar decisão no cache local
-- TODO: ngx.shared.decision_cache:set(ip, result.decision, ttl_seconds)

-- 5. Rotear
route_decision(result and result.decision or "ALLOW")
