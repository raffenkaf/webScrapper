package scrapper

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

const (
	PageTypeNone                     = "none"
	PageTypeBook                     = "book"
	PageTypeAuthor                   = "author"
	PageTypeListOfAuthors            = "list_of_authors"
	FlibustaBaseURL                  = "flibusta.is"
	BaseUserAgent                    = "Mozilla/5.0 (compatible; GoScraper/1.0)"
	RequestBaseDelayInSeconds        = 1
	RequestRandomDelayInMilliseconds = 1500
	CollyMaxDepth                    = 1
	UrlMarkerForAuthorPage           = "flibusta.is/a/"
	UrlMarkerForBookPage             = "flibusta.is/b/"
	UrlMarkerForAuthorListPage       = "flibusta.is/makebooklist"
	TTLForLinkRecheck                = 24 * time.Hour // 24 hours in seconds
)

var (
	pageType = PageTypeNone
)

// New returns a ready-to-use Colly collector with all callbacks set up.
func New() *colly.Collector {
	collector := colly.NewCollector(
		colly.Async(true),
		colly.UserAgent(BaseUserAgent),
		colly.AllowedDomains(FlibustaBaseURL),
		colly.MaxDepth(CollyMaxDepth),
	)

	// Set delay between requests (throttling)
	err := collector.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Delay:       RequestBaseDelayInSeconds * time.Second,
		RandomDelay: RequestRandomDelayInMilliseconds * time.Millisecond,
	})
	if err != nil {
		return nil
	}

	collector.OnRequest(func(request *colly.Request) {
		onRequestHandler(request)
	})

	collector.OnError(func(response *colly.Response, err error) {
		onErrorHandler(response, err)
	})

	// handle book pages
	collector.OnHTML("body", func(htmlElement *colly.HTMLElement) {
		onHtmlBodyHandler(htmlElement)
	})

	collector.OnHTML("a[href]", func(htmlElement *colly.HTMLElement) {
		onHrefHandler(htmlElement)
	})

	collector.OnScraped(func(response *colly.Response) {
		DetermineAndVisitNextLink(collector)
	})

	return collector
}

func onErrorHandler(response *colly.Response, err error) {
	fmt.Println("There is an error "+err.Error()+" while visiting the page:", response.Request.URL.String())
}

func onHrefHandler(htmlElement *colly.HTMLElement) {
	if pageType != PageTypeListOfAuthors {
		return
	}

	scrapAuthorBookListPage(htmlElement)
}

func onHtmlBodyHandler(htmlElement *colly.HTMLElement) {
	if pageType == PageTypeAuthor {
		scrapAuthorPage(htmlElement)
		rememberAuthorAsChecked(htmlElement)
	}

	if pageType == PageTypeBook {
		scrapBookPage(htmlElement)
		rememberBookAsChecked(htmlElement)
	}
}

func onRequestHandler(request *colly.Request) {
	log.Println("Visiting", request.URL.String())

	if strings.Contains(request.URL.String(), UrlMarkerForAuthorListPage) {
		pageType = PageTypeListOfAuthors
		return
	}

	if strings.Contains(request.URL.String(), UrlMarkerForAuthorPage) {
		pageType = PageTypeAuthor
		return
	}

	if strings.Contains(request.URL.String(), UrlMarkerForBookPage) {
		pageType = PageTypeBook
		return
	}

	panic("page type not supported")
}

func DetermineAndVisitNextLink(collector *colly.Collector) bool {
	nextVisitLink, isFound := determineNextBookVisitLink()

	if !isFound {
		nextVisitLink, isFound = determineNextAuthorVisitLink()
	}

	if !isFound {
		nextVisitLink, isFound = determineNextAuthorListsVisitLink()
	}

	if !isFound {
		fmt.Println("No more links to visit, exiting...")
		return false
	}

	time.Sleep(1 * time.Second)

	collector.Visit(nextVisitLink)
	return true
}

func SeedQueues() {
	pushAuthorsListBasePagesToQueue()
}
