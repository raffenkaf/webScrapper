package scrapper

import (
	"log"
	"net/http"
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
	CollyMaxDepth                    = 4
	UrlMarkerForAuthorPage           = "flibusta.is/a/"
	UrlMarkerForBookPage             = "flibusta.is/b/"
	UrlMarkerForAuthorListPage       = "flibusta.is/makebooklist"
	TTLForLinkRecheck                = 24 * time.Hour // 24 hours in seconds
	ContextKeyForRetries             = "retries"
)

var (
	pageType = PageTypeNone
)

// New returns a ready-to-use Colly collector with all callbacks set up.
func New() *colly.Collector {
	collector := colly.NewCollector(
		//colly.Async(true),
		colly.UserAgent(BaseUserAgent),
		colly.AllowedDomains(FlibustaBaseURL),
		colly.MaxDepth(CollyMaxDepth),
	)

	// Set delay between requests (throttling)
	err := collector.Limit(&colly.LimitRule{
		DomainGlob:  "flibusta.is",
		Delay:       RequestBaseDelayInSeconds * time.Second,
		RandomDelay: RequestRandomDelayInMilliseconds * time.Millisecond,
	})

	collector.WithTransport(&http.Transport{
		MaxIdleConns:       10,
		IdleConnTimeout:    30 * time.Second,
		DisableCompression: false,
	})

	collector.SetClient(&http.Client{
		Timeout: 20 * time.Second, // or longer if needed
	})

	if err != nil {
		panic(err)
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
		resetContext(response.Request.Ctx)
	})

	return collector
}

func resetContext(ctx *colly.Context) {
	ctx.Put(ContextKeyForRetries, 0)
}

func onErrorHandler(response *colly.Response, err error) {
	retries := response.Request.Ctx.GetAny(ContextKeyForRetries)

	count := 0
	if retries != nil {
		count = retries.(int)
	}

	if count < 3 {
		log.Println("Error occurred: ", response.Request.URL, "Retrying... ", count+1)
		response.Request.Ctx.Put(ContextKeyForRetries, count+1)
		time.Sleep(5 * time.Second) // wait before retrying
		response.Request.Retry()

		return
	}

	log.Fatal("There is an error "+err.Error()+" while visiting the page:", response.Request.URL.String())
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
		log.Println("No more links to visit, exiting...")
		return false
	}

	collector.Visit(nextVisitLink)
	return true
}

func SeedQueues() {
	pushAuthorsListBasePagesToQueue()
}
