package model

type Book struct {
	Id           int
	Name         string
	SeriesId     int
	AverageScore float32
}

type BookToExternalLib struct {
	Id             int
	InternalBookId int
	ExternalBookId string
	ExternalLibId  int
}

type BookToGenre struct {
	Id      int
	BookId  int
	GenreId int64
}

const (
	RedisBookToVisitQueue = "book:to:visit:queue"
	RedisCheckedBookLinks = "checked:lib_id_and_book_id:"
)
