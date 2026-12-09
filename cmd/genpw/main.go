package main

import (
	"encoding/csv"
	"errors"
	"growlink/internal/shared/config"
	"growlink/internal/shared/crypto"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(".env"); err != nil {
		slog.Error(".envのロードに失敗しました", "err", err.Error())
		os.Exit(1)
	}
}

func main() {
	args := os.Args[1:]
	pepper := config.GetPepper()
	passwords := make(map[string]string, len(args))
	errs := make([]error, 0, len(args))

	for _, arg := range args {
		pw, err := crypto.HashPassword(arg, pepper)
		if err != nil {
			errs = append(errs, err)
		}
		passwords[arg] = pw
	}
	if len(errs) > 0 {
		slog.Error("パスワードのArgon2ハッシュ化に失敗", slog.String("errors", errors.Join(errs...).Error()))
		os.Exit(2)
	}

	writer := csv.NewWriter(os.Stdout)
	writer.Write([]string{"RAW", "ARGON2"})
	for raw, hashed := range passwords {
		writer.Write([]string{raw, hashed})
	}
	writer.Flush()
	os.Exit(0)
}
