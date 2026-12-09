package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"hadezbox/models"
)

func Open(databaseURL string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN: databaseURL,
		// O endpoint "-pooler" do Neon passa por PgBouncer; o protocolo simples
		// evita conflitos de prepared statements entre conexões.
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Warn),
		TranslateError: true,
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	// O Neon suspende o banco quando ocioso; conexões velhas são descartadas antes disso.
	sqlDB.SetConnMaxIdleTime(4 * time.Minute)

	// AutoMigrate só cria tabelas e colunas que faltam; não apaga nem altera dados existentes.
	if err := db.AutoMigrate(&models.User{}, &models.Session{}, &models.DiaryEntry{}, &models.FavoriteFilm{}, &models.PickPreferences{}, &models.WatchlistItem{}); err != nil {
		return nil, fmt.Errorf("falha na migração: %w", err)
	}

	log.Println("Conectado ao PostgreSQL")
	return db, nil
}
