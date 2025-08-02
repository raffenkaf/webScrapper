package just_some_backup_files

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/PuerkitoBio/goquery"
	_ "github.com/go-sql-driver/mysql"
	"github.com/gocolly/colly/v2"
	"github.com/redis/go-redis/v9"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	PageTypeNone                  = "none"
	PageTypeBook                  = "book"
	PageTypeAuthor                = "author"
	PageTypeListOfAuthors         = "list_of_authors"
	RedisCheckedBookLinks         = "checked:lib_id_and_book_id:"
	RedisChackedAuthorLinks       = "checked:lib_id_and_author_id:"
	RedisBookToVisitQueue         = "book:to:visit:queue"
	RedisAuthorToVisitQueue       = "author:to:visit:queue"
	RedisAuthorsListsToVisitQueue = "author_lists:to:visit:queue"
	FlibustaLibraryId             = 1
	TTLForLinkRecheck             = 24 * time.Hour
	BaseAuthorsListPageUrl        = "https://flibusta.is/makebooklist?ab=ab2&sort=sln1"
	MinAuthorsListBasePage        = 0
	MaxAuthorsListBasePage        = 1
)

var (
	CurrentRedisClient *redis.Client = nil
	databaseConnection *sql.DB       = nil
	pageType           string        = PageTypeNone
)

func ex_main() {
	collector := colly.NewCollector(colly.AllowedDomains("flibusta.is"))

	collector.OnRequest(func(request *colly.Request) {
		if strings.Contains(request.URL.String(), "flibusta.is/makebooklist") {
			pageType = PageTypeListOfAuthors
			return
		}

		if strings.Contains(request.URL.String(), "flibusta.is/a/") {
			pageType = PageTypeAuthor
			return
		}

		if strings.Contains(request.URL.String(), "flibusta.is/b/") {
			pageType = PageTypeBook
			return
		}

		panic("page type not supported")
	})

	collector.OnError(func(response *colly.Response, err error) {
		fmt.Println("There is an error while visiting the page:", response.Request.URL.String())
	})

	// handle book pages
	collector.OnHTML("body", func(htmlElement *colly.HTMLElement) {
		if pageType == PageTypeAuthor {
			scrapAuthorPage(htmlElement)
			rememberAuthorAsChecked(htmlElement)
		}

		if pageType == PageTypeBook {
			scrapBookPage(htmlElement)
			rememberBookAsChecked(htmlElement)
		}
	})

	collector.OnHTML("a[href]", func(htmlElement *colly.HTMLElement) {
		if pageType != PageTypeListOfAuthors {
			return
		}

		scrapAuthorBookListPage(htmlElement)
	})

	collector.OnScraped(func(response *colly.Response) {
		determineAndVisitNextLink(collector)
	})

	pushAuthorsListBasePagesToQueue()

	determineAndVisitNextLink(collector)
}

func pushAuthorsListBasePagesToQueue() {
	var nextLink = ""

	for iterator := MinAuthorsListBasePage; iterator <= MaxAuthorsListBasePage; iterator++ {
		nextLink = BaseAuthorsListPageUrl + "&page=" + strconv.Itoa(iterator)

		getRedisClient().LPush(context.Background(), RedisAuthorsListsToVisitQueue, nextLink)
	}
}

func scrapAuthorBookListPage(htmlElement *colly.HTMLElement) {
	if !strings.Contains(htmlElement.Attr("href"), "a/") {
		return
	}

	externalAuthorId := extractAuthorIDFromURL(htmlElement.Attr("href"))

	if !isANumber(externalAuthorId) {
		return
	}

	getRedisClient().LPush(context.Background(), RedisAuthorToVisitQueue, "https://flibusta.is/a/"+externalAuthorId)
}

func rememberBookAsChecked(htmlElement *colly.HTMLElement) {
	externalAuthorId := extractBookIDFromURL(htmlElement.Request.URL.String())
	currentRedisKeyForTheBook := formRedisKeyForTheBook(FlibustaLibraryId, externalAuthorId)
	getRedisClient().Set(context.Background(), currentRedisKeyForTheBook, "checked", TTLForLinkRecheck)
}

func rememberAuthorAsChecked(htmlElement *colly.HTMLElement) {
	externalAuthorId := extractAuthorIDFromURL(htmlElement.Request.URL.String())
	redisKeyForAuthor := formRedisKeyForTheAuthor(FlibustaLibraryId, externalAuthorId)
	getRedisClient().Set(context.Background(), redisKeyForAuthor, "checked", TTLForLinkRecheck)
}

func scrapAuthorPage(htmlElement *colly.HTMLElement) {
	var internalAuthorId int64

	searchDom := htmlElement.DOM
	externalAuthorId := extractAuthorIDFromURL(htmlElement.Request.URL.String())

	searchDom.Find("a[href^='/b/']").Each(func(_ int, subSelection *goquery.Selection) {
		link, _ := subSelection.Attr("href")

		bookId := extractBookIDFromURL(link)

		if !isANumber(bookId) {
			return
		}

		getRedisClient().LPush(context.Background(), RedisBookToVisitQueue, "https://flibusta.is/b/"+bookId)
	})

	internalAuthorId = getInternalAuthorId(externalAuthorId, FlibustaLibraryId)
	if internalAuthorId < 1 {
		authorName := searchDom.Find("div#main h1.title").First().Text()
		insertAuthorIntoDb(authorName, externalAuthorId, FlibustaLibraryId)
	}
}

func insertAuthorIntoDb(authorName string, externalAuthorId string, externalLibId int) {
	insertQuery := "INSERT INTO authors (name) VALUES (?)"
	result, err := getDatabaseConnection().Exec(insertQuery, authorName)
	if err != nil {
		log.Fatal("Error inserting author:", err)
	}
	internalAuthorId, err := result.LastInsertId()

	if err != nil {
		log.Fatal("Cannot get id", err)
	}

	insertQuery = "INSERT INTO authors_to_external_libs (internal_author_id, external_author_id, external_lib_id) " +
		"VALUES (?, ?, ?)"
	getDatabaseConnection().Exec(insertQuery, internalAuthorId, externalAuthorId, externalLibId)
}

func getInternalAuthorId(externalAuthorId string, externalLibId int) int64 {
	var internalAuthorId int64

	searchQuery := "SELECT internal_author_id FROM authors_to_external_libs " +
		"WHERE external_author_id = ? AND external_lib_id = ?"
	row := getDatabaseConnection().QueryRow(searchQuery, externalAuthorId, externalLibId)
	scanErr := row.Scan(&internalAuthorId)

	if scanErr == sql.ErrNoRows {
		return -1
	}

	return internalAuthorId
}

func determineAndVisitNextLink(collector *colly.Collector) {
	nextVisitLink, isFound := determineNextBookVisitLink()

	if !isFound {
		nextVisitLink, isFound = determineNextAuthorVisitLink()
	}

	if !isFound {
		nextVisitLink, isFound = determineNextAuthorListsVisitLink()
	}

	if !isFound {
		fmt.Println("No more links to visit, exiting...")
		closeDbConnection()
		return
	}

	time.Sleep(1 * time.Second)

	collector.Visit(nextVisitLink)
}

func closeDbConnection() {
	if databaseConnection == nil {
		return
	}
	defer databaseConnection.Close()
}

func determineNextAuthorListsVisitLink() (string, bool) {
	linkToVisit, _ := getRedisClient().RPop(context.Background(), RedisAuthorsListsToVisitQueue).Result()

	if linkToVisit == "" {
		return "", false
	}

	return linkToVisit, true
}

func determineNextAuthorVisitLink() (string, bool) {
	linkToVisit, _ := getRedisClient().RPop(context.Background(), RedisAuthorToVisitQueue).Result()

	if linkToVisit == "" {
		return "", false
	}

	externalAuthorId := extractAuthorIDFromURL(linkToVisit)
	redisKeyForTheAuthor := formRedisKeyForTheAuthor(FlibustaLibraryId, externalAuthorId)
	exists, err := getRedisClient().Exists(context.Background(), redisKeyForTheAuthor).Result()

	if err != nil {
		panic(err)
	}

	if exists == 1 {
		fmt.Println("Already checked author with ID:", externalAuthorId)
		return determineNextAuthorVisitLink()
	}

	return linkToVisit, true
}

func formRedisKeyForTheAuthor(externalLibraryID int, externalAuthorId string) string {
	return RedisChackedAuthorLinks + strconv.Itoa(externalLibraryID) + ":" + externalAuthorId
}

func extractAuthorIDFromURL(linkToVisit string) string {
	authorIdWithGarbage := strings.Split(linkToVisit, "a/")[1]
	return strings.Split(authorIdWithGarbage, "/")[0]
}

func formRedisKeyForTheBook(libraryId int, externalBookId string) string {
	return RedisCheckedBookLinks + strconv.Itoa(libraryId) + ":" + externalBookId
}

func insertBookIntoDb(externalBookId string, title string) int {
	insertQuery := "INSERT INTO books (name) VALUES (?)"
	result, err := getDatabaseConnection().Exec(insertQuery, title)
	if err != nil {
		log.Fatal("Error inserting book:", err)
	}
	lastInsertId, err := result.LastInsertId()
	if err != nil {
		log.Fatal("Cannot get id", err)
	}

	insertQuery = "INSERT INTO books_to_external_libs (internal_book_id, external_book_id, external_lib_id) " +
		"VALUES (?, ?, ?)"
	getDatabaseConnection().Exec(insertQuery, lastInsertId, externalBookId, FlibustaLibraryId)

	return int(lastInsertId)
}

func determineNextBookVisitLink() (string, bool) {
	linkToVisit, _ := getRedisClient().RPop(context.Background(), RedisBookToVisitQueue).Result()

	if linkToVisit == "" {
		return "", false
	}

	externalBookId := extractBookIDFromURL(linkToVisit)
	redisKeyForTheBook := formRedisKeyForTheBook(FlibustaLibraryId, externalBookId)
	exists, err := getRedisClient().Exists(context.Background(), redisKeyForTheBook).Result()

	if err != nil {
		panic(err)
	}

	if exists == 1 {
		fmt.Println("Already checked book with ID:", externalBookId)
		return determineNextBookVisitLink()
	}

	return linkToVisit, true
}

func extractBookIDFromURL(hrefWithBookId string) string {
	bookIdWithGarbage := strings.Split(hrefWithBookId, "b/")[1]
	return strings.Split(bookIdWithGarbage, "/")[0]
}

func scrapBookPage(htmlElement *colly.HTMLElement) {
	searchDOM := htmlElement.DOM
	externalBookId := extractBookIDFromURL(htmlElement.Request.URL.String())

	internalBookId, isNecessityToCreateNewBook := getInternalBookIdByExternalBookId(externalBookId, FlibustaLibraryId)
	if isNecessityToCreateNewBook {
		bookTitle := searchDOM.Find("div#main h1.title").First().Text()
		internalBookId = insertBookIntoDb(externalBookId, bookTitle)
	}

	searchAndUpdateBookGenres(searchDOM, internalBookId)
	searchAndUpdateBookSeries(searchDOM, internalBookId)
	searchAndUpdateBookScore(searchDOM, internalBookId)
	searchAndUpdateBookAuthors(searchDOM, internalBookId)
}

func searchAndUpdateBookAuthors(dom *goquery.Selection, internalBookId int) {
	dom.Find("h1.title").NextAll().EachWithBreak(func(_ int, selection *goquery.Selection) bool {
		if selection.Is("a[href^='/a/']") {
			link, _ := selection.Attr("href")
			externalAuthorId := extractAuthorIDFromURL(link)
			createAuthorBookRelation(externalAuthorId, internalBookId, FlibustaLibraryId)
			return false
		}

		if selection.Is("p.genre") {
			return false
		}

		return true
	})
}

func createAuthorBookRelation(externalAuthorId string, internalBookId int, externalLibId int) {
	internalAuthorID := getInternalAuthorId(externalAuthorId, externalLibId)

	insertQuery := "INSERT INTO authors_to_books (author_id, book_id) VALUES (?, ?) "

	getDatabaseConnection().Exec(insertQuery, internalAuthorID, internalBookId)
}

func getInternalBookIdByExternalBookId(externalBookId string, externalLibraryId int) (int, bool) {
	var internalBookId int

	searchQuery := "SELECT internal_book_id FROM books_to_external_libs WHERE external_book_id = ? AND external_lib_id = ?"
	row := getDatabaseConnection().QueryRow(searchQuery, externalBookId, externalLibraryId)
	scanErr := row.Scan(&internalBookId)

	if scanErr == sql.ErrNoRows {
		return -1, true
	}

	return internalBookId, false
}

func searchAndUpdateBookScore(searchDOM *goquery.Selection, internalBookId int) {
	searchDOM.Find("div#newann table td").Each(func(_ int, selection *goquery.Selection) {
		evaluationText := selection.Text()

		if !strings.Contains(evaluationText, " среднее ") {
			return
		}

		averageScoreAsString := strings.Split(evaluationText, " среднее ")[1]
		averageScoreAsString = strings.Trim(averageScoreAsString, ", ")
		averageScoreAsFloat, _ := strconv.ParseFloat(averageScoreAsString, 32)

		saveAverageScoreAsEntity(averageScoreAsFloat, internalBookId, FlibustaLibraryId)
		updateBookAverageScore(averageScoreAsFloat, internalBookId)
	})
}

func searchAndUpdateBookSeries(searchDOM *goquery.Selection, internalBookId int) {
	searchDOM.Find("p.genre").Each(func(_ int, selection *goquery.Selection) {
		next := selection.Next()

		if !next.Is("a[href^='/s/']") {
			return
		}

		title := next.Find("span.h8").Text()
		seriesLink, _ := next.Attr("href")

		externalSeriesId := strings.Split(seriesLink, "s/")[1]
		internalSeriesId := findOrCreateInternalSeries(externalSeriesId, title, FlibustaLibraryId)

		query := "UPDATE books SET series_id = ? WHERE id = ?"
		_, err := getDatabaseConnection().Exec(query, internalSeriesId, internalBookId)

		if err != nil {
			fmt.Println("Error while updating series for the book:", err)
		}
	})
}

func searchAndUpdateBookGenres(searchDOM *goquery.Selection, internalBookId int) {
	deleteQuery := "DELETE FROM books_to_genres WHERE book_id = ?"
	getDatabaseConnection().Exec(deleteQuery, internalBookId)

	searchDOM.Find("p.genre a[href]").Each(func(_ int, selection *goquery.Selection) {
		if !selection.Is("a[href^='/g/']") {
			return
		}

		genreLink, _ := selection.Attr("href")
		genreName := selection.Text()

		externalGenreId := strings.Split(genreLink, "g/")[1]
		internalGenreId := findOrCreateInternalGenre(externalGenreId, genreName, FlibustaLibraryId)

		query := "INSERT INTO books_to_genres (book_id, genre_id) VALUES (?, ?)"
		result, _ := getDatabaseConnection().Exec(query, internalBookId, internalGenreId)
		_, errorInLastInsertId := result.LastInsertId()

		if errorInLastInsertId != nil {
			fmt.Println("Error while inserting genre for the book:", errorInLastInsertId)
		}
	})
}

func updateBookAverageScore(averageScore float64, internalBookId int) {
	updateQuery := "UPDATE books SET average_score = ? WHERE id = ?"
	_, err := getDatabaseConnection().Exec(updateQuery, averageScore, internalBookId)

	if err != nil {
		fmt.Println("Error while updating average score for the book:", err)
	}
}

func saveAverageScoreAsEntity(averageScore float64, internalBookId int, externalLibId int) {
	insertQuery := "INSERT INTO external_average_scores (book_id, score, external_lib_id) VALUES (?, ?, ?) " +
		"ON DUPLICATE KEY UPDATE score = VALUES (score)"

	_, err := getDatabaseConnection().Exec(insertQuery, internalBookId, averageScore, externalLibId)

	if err != nil {
		fmt.Println("Error while inserting average score:", err)
	}
}

func findOrCreateInternalSeries(externalSeriesId string, title string, externalLibraryId int) int64 {
	var internalSeriesId int64

	query := "SELECT internal_series_id FROM series_to_external_libs WHERE external_series_id = ? AND external_lib_id = ?"
	result := getDatabaseConnection().QueryRow(query, externalSeriesId, externalLibraryId)
	scanErr := result.Scan(&internalSeriesId)

	if scanErr != sql.ErrNoRows {
		return internalSeriesId
	}

	insertQuery := "INSERT INTO series(name) VALUES (?)"
	insertResult, _ := getDatabaseConnection().Exec(insertQuery, title)
	internalSeriesId, _ = insertResult.LastInsertId()

	insertQuery = "INSERT INTO series_to_external_libs(internal_series_id, external_series_id, external_lib_id) VALUES (?,?,?)"
	getDatabaseConnection().Exec(insertQuery, internalSeriesId, externalSeriesId, externalLibraryId)
	return internalSeriesId
}

func findOrCreateInternalGenre(externalGenreId string, genreName string, libraryID int) int64 {
	var internalGenreId int64

	query := "SELECT internal_genre_id FROM genres_to_external_libs WHERE external_genre_id = ? AND external_lib_id = ?"
	result := getDatabaseConnection().QueryRow(query, externalGenreId, libraryID)
	scanErr := result.Scan(&internalGenreId)

	if scanErr != sql.ErrNoRows {
		return internalGenreId
	}

	insertQuery := "INSERT INTO genres(name) VALUES (?)"
	insertResult, _ := getDatabaseConnection().Exec(insertQuery, genreName)
	internalGenreId, _ = insertResult.LastInsertId()

	insertQuery = "INSERT INTO genres_to_external_libs(internal_genre_id, external_genre_id, external_lib_id) VALUES (?,?,?)"
	getDatabaseConnection().Exec(insertQuery, internalGenreId, externalGenreId, libraryID)
	return internalGenreId
}

func isANumber(checkedValue string) bool {
	if _, err := strconv.ParseInt(checkedValue, 10, 64); err == nil {
		return true
	}

	return false
}

func getDatabaseConnection() *sql.DB {
	if databaseConnection == nil {
		dsn := "youruser:yourpassword@tcp(127.0.0.1:3306)/test_db_for_go"
		localDatabaseConnection, err := sql.Open("mysql", dsn)
		if err != nil {
			log.Fatal("Failed to connect:", err)
		}
		databaseConnection = localDatabaseConnection
	}
	return databaseConnection
}

func getRedisClient() *redis.Client {
	if CurrentRedisClient != nil {
		return CurrentRedisClient
	}

	CurrentRedisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // No password set
		DB:       0,  // Use default DB
		Protocol: 2,  // Connection protocol
	})

	return CurrentRedisClient
}
