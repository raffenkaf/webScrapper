package scrapper

import (
	"context"
	"github.com/gocolly/colly/v2"
	"myWebScrapper/src/internal/cache"
	"myWebScrapper/src/internal/helpers"
	models "myWebScrapper/src/internal/model"
	"strconv"
	"strings"
)

func pushAuthorsListBasePagesToQueue() {
	var nextLink = ""

	for iterator := models.MinAuthorsListBasePage; iterator <= models.MaxAuthorsListBasePage; iterator++ {
		nextLink = models.BaseAuthorsListPageUrl + "&page=" + strconv.Itoa(iterator)

		cache.Client.LPush(context.Background(), models.RedisAuthorsListsToVisitQueue, nextLink)
	}
}

func scrapAuthorBookListPage(htmlElement *colly.HTMLElement) {
	if !strings.Contains(htmlElement.Attr("href"), "a/") {
		return
	}

	externalAuthorId := extractAuthorIDFromURL(htmlElement.Attr("href"))

	if !helpers.IsANumber(externalAuthorId) {
		return
	}

	cache.Client.LPush(context.Background(), models.RedisAuthorToVisitQueue, "https://flibusta.is/a/"+externalAuthorId)
}

func determineNextAuthorListsVisitLink() (string, bool) {
	linkToVisit, _ := cache.Client.RPop(context.Background(), models.RedisAuthorsListsToVisitQueue).Result()

	if linkToVisit == "" {
		return "", false
	}

	return linkToVisit, true
}
