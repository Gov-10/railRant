package main
import (
	"log/slog"
	"os"
	"github.com/joho/godotenv"
)
func main(){
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level:slog.LevelInfo}))
	slog.SetDefault(logger)
	if err := godotenv.Load(); err != nil{
		slog.Error("failed_to_load_env", "error", err.Error())
		os.Exit(1)
	}
}

