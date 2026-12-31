package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)
func main(){
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo,}))
	slog.SetDefault(logger)
	if err := godotenv.Load(); err != nil{
		slog.Error("env_loading_error", "error", err.Error())
		os.Exit(1)
	}
	mux := http.NewServeMux()
	if er := http.ListenAndServe(os.Getenv("RENDER_PORT"), mux); er != nil{
		slog.Error("server_start_error", "error", er.Error())
		os.Exit(1)
	}
}
