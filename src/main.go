package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"

	Settings "fabiomartineli/test_viper/src/settings"
)

func main() {
	godotenv.Load("./src/config/.env")

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	router := http.NewServeMux()
	env := os.Getenv("APP_ENV")

	var cacheSettings Settings.CacheSettings
	var storageSettings Settings.StorageSettings
	var commonValue string

	if env == "" {
		env = "dev"
	}

	viper.SetConfigType("json")
	viper.AddConfigPath("./src/config")

	viper.SetConfigName(env)
	if err := viper.ReadInConfig(); err != nil {
		logger.Error("Erro ao ler arquivo de configuração", "file", env, "error", err)
	}

	viper.AutomaticEnv()

	if err := viper.UnmarshalKey("CacheSettings", &cacheSettings); err != nil {
		logger.Error("Erro ao decodificar CacheSettings: ", "error", err)
	}

	if err := viper.UnmarshalKey("StorageSettings", &storageSettings); err != nil {
		logger.Error("Erro ao decodificar StorageSettings: ", "error", err)
	}

	if err := viper.UnmarshalKey("CommonValue", &commonValue); err != nil {
		logger.Error("Erro ao decodificar CommonValue: ", "error", err)
	}

	router.HandleFunc("GET /settings", func(w http.ResponseWriter, r *http.Request) {
		response := struct {
			Storage     Settings.StorageSettings
			Cache       Settings.CacheSettings
			CommonValue string
		}{
			Storage:     storageSettings,
			Cache:       cacheSettings,
			CommonValue: commonValue,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	server := http.Server{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  2 * time.Minute,
		Handler:      router,
		Addr:         ":8080",
	}

	if err := server.ListenAndServe(); err != nil {
		logger.Error("[SERVER] - Error to initialize server...")
	}
}
