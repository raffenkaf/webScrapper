package repositories

import (
	"database/sql"
	"log"
	"myWebScrapper/src/internal/db"
	"myWebScrapper/src/internal/model"
)

func CreateAuthor(author model.Author) int64 {
	insertQuery := "INSERT INTO authors (name) VALUES (?)"
	result, err := db.DB.Exec(insertQuery, author.Name)
	if err != nil {
		log.Fatal("Error inserting author:", err)
	}
	internalAuthorId, err := result.LastInsertId()

	if err != nil {
		log.Fatal("Cannot get id", err)
	}

	return internalAuthorId
}

func BindAuthorsToExternalLib(authorToExternalLibBinding model.AuthorToExternalLib) {
	insertQuery := "INSERT INTO authors_to_external_libs (internal_author_id, external_author_id, external_lib_id) VALUES (?, ?, ?)"

	_, err := db.DB.Exec(
		insertQuery,
		authorToExternalLibBinding.InternalAuthorId,
		authorToExternalLibBinding.ExternalAuthorId,
		authorToExternalLibBinding.ExternalLibId,
	)

	if err != nil {
		log.Fatal("Error binding author to external lib:", err)
	}
}

func GetInternalAuthorIdByExternalId(externalAuthorId string, externalLibId int) int64 {
	var internalAuthorId int64

	searchQuery := "SELECT internal_author_id FROM authors_to_external_libs " +
		"WHERE external_author_id = ? AND external_lib_id = ?"
	row := db.DB.QueryRow(searchQuery, externalAuthorId, externalLibId)
	scanErr := row.Scan(&internalAuthorId)

	if scanErr == sql.ErrNoRows {
		return -1
	}

	return internalAuthorId
}

func BindAuthorToBook(authorToBookBinding model.AuthorToBook) {
	insertQuery := "INSERT INTO authors_to_books (author_id, book_id) VALUES (?, ?)"

	_, err := db.DB.Exec(insertQuery, authorToBookBinding.AuthorId, authorToBookBinding.BookId)
	if err != nil {
		log.Fatal("Error binding author to book:", err, authorToBookBinding.AuthorId, authorToBookBinding.BookId)
	}
}
