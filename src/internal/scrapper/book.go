package scrapper

import (
	"context"
	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
	"log"
	"myWebScrapper/src/internal/cache"
	model2 "myWebScrapper/src/internal/model"
	repositories2 "myWebScrapper/src/internal/repositories"
	"strconv"
	"strings"
)

func formRedisKeyForTheBook(libraryId int, externalBookId string) string {
	return model2.RedisCheckedBookLinks + strconv.Itoa(libraryId) + ":" + externalBookId
}

func determineNextBookVisitLink() (string, bool) {
	linkToVisit, _ := cache.Client.RPop(context.Background(), model2.RedisBookToVisitQueue).Result()

	if linkToVisit == "" {
		return "", false
	}

	externalBookId := extractBookIDFromURL(linkToVisit)
	redisKeyForTheBook := formRedisKeyForTheBook(model2.FlibustaLibraryId, externalBookId)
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

	internalBookId, isNecessityToCreateNewBook := repositories2.GetInternalBookIdByExternalBookId(externalBookId, model2.FlibustaLibraryId)
	if isNecessityToCreateNewBook {
		bookTitle := searchDOM.Find("div#main h1.title").First().Text()
		internalBookId = repositories2.CreateBook(model2.Book{
			Name: bookTitle,
		})
		repositories2.BindBookToExternalLib(model2.BookToExternalLib{
			ExternalBookId: externalBookId,
			InternalBookId: internalBookId,
			ExternalLibId:  model2.FlibustaLibraryId,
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
		internalAuthorId := repositories2.GetInternalAuthorIdByExternalId(externalAuthorId, model2.FlibustaLibraryId)

		if internalAuthorId < 1 {
			authorName := selection.Text()
			internalAuthorId = repositories2.CreateAuthor(model2.Author{Name: authorName})

			repositories2.BindAuthorsToExternalLib(model2.AuthorToExternalLib{
				InternalAuthorId: internalAuthorId,
				ExternalAuthorId: externalAuthorId,
				ExternalLibId:    model2.FlibustaLibraryId,
			})
		}

		repositories2.BindAuthorToBook(model2.AuthorToBook{AuthorId: internalAuthorId, BookId: internalBookId})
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

		repositories2.CreateBookExternalScore(
			model2.BookExternalScore{
				BookId:        internalBookId,
				Score:         float32(averageScoreAsFloat),
				ExternalLibId: model2.FlibustaLibraryId,
			})

		repositories2.UpdateBookAverageScore(averageScoreAsFloat, internalBookId)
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
		internalSeriesId, needToCreateNewSeries := repositories2.GetInternalSeriesIdByExternalId(externalSeriesId, model2.FlibustaLibraryId)

		if needToCreateNewSeries {
			internalSeriesId = repositories2.CreateSeries(model2.Series{Name: title})
			repositories2.BindSeriesToExternalLib(model2.SeriesToExternalLib{
				ExternalSeriesId: externalSeriesId,
				InternalSeriesId: internalSeriesId,
				ExternalLibId:    model2.FlibustaLibraryId,
			})
		}

		repositories2.UpdateBookSeriesId(internalBookId, internalSeriesId)
	})
}

func searchAndUpdateBookGenres(searchDOM *goquery.Selection, internalBookId int) {
	repositories2.UnbindBookFromGenres(internalBookId)

	searchDOM.Find("p.genre a[href]").Each(func(_ int, selection *goquery.Selection) {
		if !selection.Is("a[href^='/g/']") {
			return
		}

		genreLink, _ := selection.Attr("href")
		genreName := selection.Text()

		externalGenreId := strings.Split(genreLink, "g/")[1]

		internalGenreId, needToCreateNew := repositories2.GetInternalGenreIdByExternalId(externalGenreId, model2.FlibustaLibraryId)

		if needToCreateNew {
			internalGenreId = repositories2.CreateGenre(model2.Genre{Name: genreName})
			repositories2.BindGenreToExternalLib(model2.GenreToExternalLib{
				ExternalGenreId: externalGenreId,
				InternalGenreId: internalGenreId,
				ExternalLibId:   model2.FlibustaLibraryId,
			})
		}

		repositories2.BindBookToGenre(model2.BookToGenre{
			BookId:  internalBookId,
			GenreId: internalGenreId,
		})
	})
}

func rememberBookAsChecked(htmlElement *colly.HTMLElement) {
	externalAuthorId := extractBookIDFromURL(htmlElement.Request.URL.String())
	currentRedisKeyForTheBook := formRedisKeyForTheBook(model2.FlibustaLibraryId, externalAuthorId)
	cache.Client.Set(context.Background(), currentRedisKeyForTheBook, "checked", TTLForLinkRecheck)
}
