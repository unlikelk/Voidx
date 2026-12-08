// cmd/server/main.go — Entry point do Go backend
// Responsável por: inicializar config, storage, engine de regras e HTTP server
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gateway/internal/api"
	"gateway/internal/config"
	"gateway/internal/rules"
	"gateway/internal/storage"
)

func main() {
	// -------------------------------------------------------------------------
	// 1. Carregar configuração do arquivo YAML + variáveis de ambiente
	// -------------------------------------------------------------------------
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("[main] falha ao carregar config: %v", err)
	}

	// -------------------------------------------------------------------------
	// 2. Inicializar conexão com Redis
	// -------------------------------------------------------------------------
	redisClient, err := storage.NewRedisClient(cfg.Redis)
	if err != nil {
		log.Fatalf("[main] falha ao conectar ao Redis: %v", err)
	}
	defer redisClient.Close()

	// -------------------------------------------------------------------------
	// 3. Inicializar conexão com PostgreSQL
	// -------------------------------------------------------------------------
	pgClient, err := storage.NewPostgresClient(cfg.Postgres)
	if err != nil {
		log.Fatalf("[main] falha ao conectar ao Postgres: %v", err)
	}
	defer pgClient.Close()

	// -------------------------------------------------------------------------
	// 4. Executar migrações do banco
	// -------------------------------------------------------------------------
	if err := pgClient.Migrate(); err != nil {
		log.Fatalf("[main] falha nas migrações: %v", err)
	}

	// -------------------------------------------------------------------------
	// 5. Inicializar o motor de regras a partir do rules.yaml
	// -------------------------------------------------------------------------
	engine, err := rules.NewEngine(cfg.Rules)
	if err != nil {
		log.Fatalf("[main] falha ao carregar regras: %v", err)
	}

	// -------------------------------------------------------------------------
	// 6. Configurar handlers HTTP
	// -------------------------------------------------------------------------
	handler := api.NewHandler(api.HandlerDeps{
		Config:      cfg,
		RedisClient: redisClient,
		PgClient:    pgClient,
		RulesEngine: engine,
	})

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// -------------------------------------------------------------------------
	// 7. Iniciar servidor HTTP com graceful shutdown
	// -------------------------------------------------------------------------
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Canal para receber sinais do OS
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("[main] servidor iniciado em %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[main] ListenAndServe: %v", err)
		}
	}()

	// Aguarda sinal de encerramento
	<-quit
	log.Println("[main] encerrando servidor...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[main] shutdown forçado: %v", err)
	}

	log.Println("[main] servidor encerrado com sucesso.")
}
