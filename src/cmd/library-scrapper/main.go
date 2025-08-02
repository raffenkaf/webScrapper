package main

import (
	_ "context"
	"myWebScrapper/src/internal/cache"
	"myWebScrapper/src/internal/config"
	"myWebScrapper/src/internal/db"
	"myWebScrapper/src/internal/scrapper"

	//"github.com/go-sql-driver/mysql"
	"log"
)

func main() {
	cfg := config.Load() // read env / flags

	if _, err := db.Connect(db.Config(cfg.MySQL)); err != nil {
		log.Fatal(err)
	}

	if err := cache.Connect(cache.Config(cfg.RedisConfig)); err != nil {
		log.Fatal(err)
	}

	collector := scrapper.New()
	scrapper.SeedQueues()
	scrapper.DetermineAndVisitNextLink(collector)
}
