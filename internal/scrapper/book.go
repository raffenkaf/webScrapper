package scrapper

import (
	"context"
	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
	"log"
	"myWebScrapper/internal/cache"
	"myWebScrapper/internal/model"
	"myWebScrapper/internal/repositories"
	"strconv"
	"strings"
)

func formRedisKeyForTheBook(libraryId int, externalBookId string) string {
	return model.RedisCheckedBookLinks + strconv.Itoa(libraryId) + ":" + externalBookId
}

func determineNextBookVisitLink() (string, bool) {
	linkToVisit, _ := cache.Client.RPop(context.Background(), model.RedisBookToVisitQueue).Result()

	if linkToVisit == "" {
		return "", false
	}

	externalBookId := extractBookIDFromURL(linkToVisit)
	redisKeyForTheBook := formRedisKeyForTheBook(model.FlibustaLibraryId, externalBookId)
	exists, err := cache.Client.Exists(context.Background(), redisKeyForTheBook).Result()

	if err != nil {
		panic(err)
	}

	if exists == 1 {
		log.Println("Already checked book with ID:", externalBookId)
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

	internalBookId, isNecessityToCreateNewBook := repositories.GetInternalBookIdByExternalBookId(externalBookId, model.FlibustaLibraryId)
	if isNecessityToCreateNewBook {
		bookTitle := searchDOM.Find("div#main h1.title").First().Text()
		internalBookId = repositories.CreateBook(model.Book{
			Name: bookTitle,
		})
		repositories.BindBookToExternalLib(model.BookToExternalLib{
			ExternalBookId: externalBookId,
			InternalBookId: internalBookId,
			ExternalLibId:  model.FlibustaLibraryId,
		})
	}

	searchAndUpdateBookGenres(searchDOM, internalBookId)
	searchAndUpdateBookSeries(searchDOM, internalBookId)
	searchAndUpdateBookScore(searchDOM, internalBookId)
	searchAndUpdateBookAuthors(searchDOM, internalBookId)
}

func searchAndUpdateBookAuthors(dom *goquery.Selection, internalBookId int) {
	dom.Find("h1.title").NextAll().EachWithBreak(func(_ int, selection *goquery.Selection) bool {
		if selection.Is("div") {
			return false
		}

		if !selection.Is("a[href^='/a/']") {
			return true
		}

		link, _ := selection.Attr("href")
		externalAuthorId := extractAuthorIDFromURL(link)
		internalAuthorId := repositories.GetInternalAuthorIdByExternalId(externalAuthorId, model.FlibustaLibraryId)

		if internalAuthorId < 1 {
			authorName := selection.Text()
			internalAuthorId = repositories.CreateAuthor(model.Author{Name: authorName})

			repositories.BindAuthorsToExternalLib(model.AuthorToExternalLib{
				InternalAuthorId: internalAuthorId,
				ExternalAuthorId: externalAuthorId,
				ExternalLibId:    model.FlibustaLibraryId,
			})
		}

		repositories.BindAuthorToBook(model.AuthorToBook{AuthorId: internalAuthorId, BookId: internalBookId})
		return true
	})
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

		repositories.CreateBookExternalScore(
			model.BookExternalScore{
				BookId:        internalBookId,
				Score:         float32(averageScoreAsFloat),
				ExternalLibId: model.FlibustaLibraryId,
			})

		repositories.UpdateBookAverageScore(averageScoreAsFloat, internalBookId)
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
		internalSeriesId, needToCreateNewSeries := repositories.GetInternalSeriesIdByExternalId(externalSeriesId, model.FlibustaLibraryId)

		if needToCreateNewSeries {
			internalSeriesId = repositories.CreateSeries(model.Series{Name: title})
			repositories.BindSeriesToExternalLib(model.SeriesToExternalLib{
				ExternalSeriesId: externalSeriesId,
				InternalSeriesId: internalSeriesId,
				ExternalLibId:    model.FlibustaLibraryId,
			})
		}

		repositories.UpdateBookSeriesId(internalBookId, internalSeriesId)
	})
}

func searchAndUpdateBookGenres(searchDOM *goquery.Selection, internalBookId int) {
	repositories.UnbindBookFromGenres(internalBookId)

	searchDOM.Find("p.genre a[href]").Each(func(_ int, selection *goquery.Selection) {
		if !selection.Is("a[href^='/g/']") {
			return
		}

		genreLink, _ := selection.Attr("href")
		genreName := selection.Text()

		externalGenreId := strings.Split(genreLink, "g/")[1]

		internalGenreId, needToCreateNew := repositories.GetInternalGenreIdByExternalId(externalGenreId, model.FlibustaLibraryId)

		if needToCreateNew {
			internalGenreId = repositories.CreateGenre(model.Genre{Name: genreName})
			repositories.BindGenreToExternalLib(model.GenreToExternalLib{
				ExternalGenreId: externalGenreId,
				InternalGenreId: internalGenreId,
				ExternalLibId:   model.FlibustaLibraryId,
			})
		}

		repositories.BindBookToGenre(model.BookToGenre{
			BookId:  internalBookId,
			GenreId: internalGenreId,
		})
	})
}

func rememberBookAsChecked(htmlElement *colly.HTMLElement) {
	externalAuthorId := extractBookIDFromURL(htmlElement.Request.URL.String())
	currentRedisKeyForTheBook := formRedisKeyForTheBook(model.FlibustaLibraryId, externalAuthorId)
	cache.Client.Set(context.Background(), currentRedisKeyForTheBook, "checked", TTLForLinkRecheck)
}
