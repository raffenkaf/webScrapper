package just_some_backup_files

import (
	"database/sql"
	"fmt"
	"github.com/go-rod/rod"
	_ "github.com/go-sql-driver/mysql"
	"log"
	"strings"
)

func mainAI() {
	browser := rod.New().MustConnect()
	defer browser.MustClose()

	page := browser.MustPage("https://clutch.co/it-services")

	page.MustWaitLoad()

	parents := page.MustElementsX("//li[contains(concat(' ', @class, ' '), ' provider-list-item')]")

	dsn := "youruser:yourpassword@tcp(127.0.0.1:3306)/test_db_for_go"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}

	for _, parent := range parents {
		companyName := parent.MustElement("a.provider__title-link").MustText()
		companyLogoUrlRef := parent.MustElement("a img").MustAttribute("src")
		companyGeo := parent.MustElement("div.location").MustText()
		companyHourlyRate := parent.MustElement("div.hourly-rate").MustText()
		companyEmployeesCount := parent.MustElement("div.employees-count").MustText()
		companyWebsiteProfileUrlRef := parent.MustElement("a.directory_profile").MustAttribute("href")

		companyName = strings.TrimSpace(companyName)
		companyLogoUrl := strings.TrimSpace(*companyLogoUrlRef)
		companyGeo = strings.TrimSpace(companyGeo)
		companyHourlyRate = strings.TrimSpace(companyHourlyRate)
		companyEmployeesCount = strings.TrimSpace(companyEmployeesCount)
		companyWebsiteProfileUrl := strings.TrimSpace(*companyWebsiteProfileUrlRef)

		fmt.Println(companyName, companyLogoUrl, companyGeo, companyHourlyRate, companyEmployeesCount, companyWebsiteProfileUrl)

		query := "INSERT INTO companies (name, logo_link, geo, hourly_rate, employees_count, profile_url)" +
			" VALUES (?, ?, ?, ?, ?, ?)"
		_, err := db.Exec(query, companyName, companyLogoUrl, companyGeo, companyHourlyRate, companyEmployeesCount, companyWebsiteProfileUrl)
		if err != nil {
			log.Fatal("Insert failed:", err)
		}
	}

	defer db.Close()
}

//func getRedisClient() *cache.Client {
//	if CurrentRedisClient != nil {
//		return CurrentRedisClient
//	}
//
//	CurrentRedisClient := cache.NewClient(&cache.Options{
//		Addr:     "localhost:6379",
//		Password: "", // No password set
//		DB:       0,  // Use default DB
//		Protocol: 2,  // Connection protocol
//	})
//
//	return CurrentRedisClient
//}
