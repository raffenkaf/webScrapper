package model

type Genre struct {
	Id   int
	Name string
}

type GenreToExternalLib struct {
	Id              int
	InternalGenreId int64
	ExternalGenreId string
	ExternalLibId   int
}
