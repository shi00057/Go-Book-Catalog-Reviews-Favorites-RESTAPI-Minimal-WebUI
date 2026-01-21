package main

import (
	"context"
	"log/slog"
	"os"

	"bookhub/internal/config"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type seedBook struct {
	Title       string
	Author      string
	ISBN        *string
	Description string
	Tags        []string
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("config error", slog.String("error", err.Error()))
		os.Exit(1)
	}

	db, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		logger.Error("db error", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	if err := seedAdmin(db); err != nil {
		logger.Error("seed admin error", slog.String("error", err.Error()))
		os.Exit(1)
	}
	if err := seedBooks(db); err != nil {
		logger.Error("seed books error", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("seed completed")
}

func seedAdmin(db *pgxpool.Pool) error {
	hash, err := bcrypt.GenerateFromPassword([]byte("Admin12345!"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.Exec(context.Background(), `
		INSERT INTO users (id, username, email, password_hash, role, created_at)
		VALUES ($1, $2, $3, $4, 'admin', NOW())
		ON CONFLICT DO NOTHING`,
		uuid.NewString(), "admin", "admin@local", string(hash),
	)
	return err
}

func seedBooks(db *pgxpool.Pool) error {
	books := []seedBook{
		{Title: "The Silent Harbor", Author: "Mia Clarke", ISBN: strPtr("9780000000001"), Description: "A mystery in a fogbound town.", Tags: []string{"mystery", "drama"}},
		{Title: "Orbit of Ash", Author: "Kenji Ro", ISBN: strPtr("9780000000002"), Description: "Sci-fi survival after a shattered moon.", Tags: []string{"sci-fi", "adventure"}},
		{Title: "Glass Orchard", Author: "Amelia Hart", ISBN: strPtr("9780000000003"), Description: "Family secrets in a coastal orchard.", Tags: []string{"family", "fiction"}},
		{Title: "Mountaineer", Author: "Ravi Singh", ISBN: strPtr("9780000000004"), Description: "A climber's fight with the impossible.", Tags: []string{"adventure", "biography"}},
		{Title: "The Ninth Ledger", Author: "Elena Torres", ISBN: strPtr("9780000000005"), Description: "A heist through a city of vaults.", Tags: []string{"thriller", "heist"}},
		{Title: "Rust and Rain", Author: "Dylan Wu", ISBN: strPtr("9780000000006"), Description: "Post-industrial love story.", Tags: []string{"romance", "fiction"}},
		{Title: "The Garden of Codes", Author: "Priya Sen", ISBN: strPtr("9780000000007"), Description: "Short stories about memory and machines.", Tags: []string{"short", "sci-fi"}},
		{Title: "Riverwide", Author: "Nora Evans", ISBN: strPtr("9780000000008"), Description: "A slow journey down a changing river.", Tags: []string{"travel", "nature"}},
		{Title: "Twin Suns", Author: "Luca Meier", ISBN: strPtr("9780000000009"), Description: "Politics on a binary star colony.", Tags: []string{"sci-fi", "politics"}},
		{Title: "The Copper Treaty", Author: "Isabel Young", ISBN: strPtr("9780000000010"), Description: "A treaty that ends a century of war.", Tags: []string{"fantasy", "epic"}},
	}

	for _, b := range books {
		_, err := db.Exec(context.Background(), `
			INSERT INTO books (id, title, author, isbn, description, tags, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW())
			ON CONFLICT (isbn) DO NOTHING`,
			uuid.NewString(), b.Title, b.Author, b.ISBN, b.Description, b.Tags,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func strPtr(s string) *string {
	return &s
}
