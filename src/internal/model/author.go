package model

type Author struct {
	Id   int
	Name string
}

type AuthorToBook struct {
	Id       int
	AuthorId int64
	BookId   int
}

type AuthorToExternalLib struct {
	Id               int
	InternalAuthorId int64
	ExternalAuthorId string
	ExternalLibId    int
}

const (
	RedisAuthorToVisitQueue = "author:to:visit:queue"
	RedisChackedAuthorLinks = "checked:lib_id_and_author_id:"
)
