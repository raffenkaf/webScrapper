package scrapper

import (
	"context"
	"github.com/gocolly/colly/v2"
	"myWebScrapper/internal/cache"
	"myWebScrapper/internal/helpers"
	"myWebScrapper/internal/model"
	"strconv"
	"strings"
)

func pushAuthorsListBasePagesToQueue() {
	var nextLink = ""

	for iterator := model.MinAuthorsListBasePage; iterator <= model.MaxAuthorsListBasePage; iterator++ {
		nextLink = model.BaseAuthorsListPageUrl + "&page=" + strconv.Itoa(iterator)

		cache.Client.LPush(context.Background(), model.RedisAuthorsListsToVisitQueue, nextLink)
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

	cache.Client.LPush(context.Background(), model.RedisAuthorToVisitQueue, "https://flibusta.is/a/"+externalAuthorId)
}

func determineNextAuthorListsVisitLink() (string, bool) {
	linkToVisit, _ := cache.Client.RPop(context.Background(), model.RedisAuthorsListsToVisitQueue).Result()

	if linkToVisit == "" {
		return "", false
	}

	return linkToVisit, true
}
