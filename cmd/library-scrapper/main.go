package main

import (
	_ "context"
	//"github.com/go-sql-driver/mysql"
	"log"
	"myWebScrapper/internal/cache"
	"myWebScrapper/internal/config"
	"myWebScrapper/internal/db"
	"myWebScrapper/internal/scrapper"
)

func main() {
	cfg := config.Load() // read env / flags
	if _, err := db.Connect(db.Config(cfg.MySQL)); err != nil {
		log.Fatal(err)
	}
	if err := cache.Connect(cache.Config(cfg.Redis)); err != nil {
		log.Fatal(err)
	}

	//collector := scrapper.New()
	scrapper.SeedQueues()
	//scrapper.DetermineAndVisitNextLink(collector)
}
