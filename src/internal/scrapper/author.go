package scrapper

import (
	"context"
	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
	"log"
	"myWebScrapper/src/internal/cache"
	"myWebScrapper/src/internal/helpers"
	model2 "myWebScrapper/src/internal/model"
	"myWebScrapper/src/internal/repositories"
	"strconv"
	"strings"
)

func scrapAuthorPage(htmlElement *colly.HTMLElement) {
	var internalAuthorId int64

	searchDom := htmlElement.DOM
	externalAuthorId := extractAuthorIDFromURL(htmlElement.Request.URL.String())

	searchDom.Find("div#main form a[href^='/b/']").Each(func(_ int, subSelection *goquery.Selection) {
		link, _ := subSelection.Attr("href")

		bookId := extractBookIDFromURL(link)

		if !helpers.IsANumber(bookId) {
			return
		}

		cache.Client.LPush(context.Background(), model2.RedisBookToVisitQueue, "https://flibusta.is/b/"+bookId)
	})

	internalAuthorId = repositories.GetInternalAuthorIdByExternalId(externalAuthorId, model2.FlibustaLibraryId)
	if internalAuthorId < 1 {
		authorName := searchDom.Find("div#main h1.title").First().Text()
		internalAuthorId = repositories.CreateAuthor(model2.Author{Name: authorName})

		repositories.BindAuthorsToExternalLib(model2.AuthorToExternalLib{
			InternalAuthorId: internalAuthorId,
			ExternalAuthorId: externalAuthorId,
			ExternalLibId:    model2.FlibustaLibraryId,
		})
	}
}

func determineNextAuthorVisitLink() (string, bool) {
	linkToVisit, _ := cache.Client.RPop(context.Background(), model2.RedisAuthorToVisitQueue).Result()

	if linkToVisit == "" {
		return "", false
	}

	externalAuthorId := extractAuthorIDFromURL(linkToVisit)
	redisKeyForTheAuthor := formRedisKeyForTheAuthor(model2.FlibustaLibraryId, externalAuthorId)
	exists, err := cache.Client.Exists(context.Background(), redisKeyForTheAuthor).Result()

	if err != nil {
		panic(err)
	}

	if exists == 1 {
		log.Println("Already checked author with ID:", externalAuthorId)
		return determineNextAuthorVisitLink()
	}

	return linkToVisit, true
}

func formRedisKeyForTheAuthor(externalLibraryID int, externalAuthorId string) string {
	return model2.RedisChackedAuthorLinks + strconv.Itoa(externalLibraryID) + ":" + externalAuthorId
}

func rememberAuthorAsChecked(htmlElement *colly.HTMLElement) {
	externalAuthorId := extractAuthorIDFromURL(htmlElement.Request.URL.String())
	redisKeyForAuthor := formRedisKeyForTheAuthor(model2.FlibustaLibraryId, externalAuthorId)
	cache.Client.Set(context.Background(), redisKeyForAuthor, "checked", TTLForLinkRecheck)
}

func extractAuthorIDFromURL(linkToVisit string) string {
	authorIdWithGarbage := strings.Split(linkToVisit, "a/")[1]
	return strings.Split(authorIdWithGarbage, "/")[0]
}
