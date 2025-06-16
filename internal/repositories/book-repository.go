package repositories

import (
	"database/sql"
	"fmt"
	"log"
	"myWebScrapper/internal/db"
	"myWebScrapper/internal/model"
)

func CreateBook(book model.Book) int {
	insertQuery := "INSERT INTO books (name) VALUES (?)"
	result, err := db.DB.Exec(insertQuery, book.Name)
	if err != nil {
		log.Fatal("Error inserting book:", err)
	}
	lastInsertId, err := result.LastInsertId()
	if err != nil {
		log.Fatal("Cannot get id", err)
	}

	return int(lastInsertId)
}

func BindBookToExternalLib(bookToExternalLibBinding model.BookToExternalLib) {
	insertQuery := "INSERT INTO books_to_external_libs (internal_book_id, external_book_id, external_lib_id) VALUES (?, ?, ?)"
	db.DB.Exec(
		insertQuery,
		bookToExternalLibBinding.InternalBookId,
		bookToExternalLibBinding.ExternalBookId,
		bookToExternalLibBinding.ExternalLibId,
	)
}

func GetInternalBookIdByExternalBookId(externalBookId string, externalLibraryId int) (int, bool) {
	var internalBookId int

	searchQuery := "SELECT internal_book_id FROM books_to_external_libs WHERE external_book_id = ? AND external_lib_id = ?"
	row := db.DB.QueryRow(searchQuery, externalBookId, externalLibraryId)
	scanErr := row.Scan(&internalBookId)

	if scanErr == sql.ErrNoRows {
		return -1, true
	}

	return internalBookId, false
}

func UnbindBookFromGenres(internalBookId int) {
	deleteQuery := "DELETE FROM books_to_genres WHERE book_id = ?"
	db.DB.Exec(deleteQuery, internalBookId)
}

func BindBookToGenre(bookToGenreBinding model.BookToGenre) {
	query := "INSERT INTO books_to_genres (book_id, genre_id) VALUES (?, ?)"
	result, _ := db.DB.Exec(
		query,
		bookToGenreBinding.BookId,
		bookToGenreBinding.GenreId,
	)
	_, errorInLastInsertId := result.LastInsertId()

	if errorInLastInsertId != nil {
		fmt.Println("Error while inserting genre for the book:", errorInLastInsertId)
	}
}

func UpdateBookAverageScore(averageScore float64, internalBookId int) {
	updateQuery := "UPDATE books SET average_score = ? WHERE id = ?"
	_, err := db.DB.Exec(updateQuery, averageScore, internalBookId)

	if err != nil {
		fmt.Println("Error while updating average score for the book:", err)
	}
}

func UpdateBookSeriesId(bookId int, seriesId int64) {
	query := "UPDATE books SET series_id = ? WHERE id = ?"
	_, err := db.DB.Exec(query, seriesId, bookId)

	if err != nil {
		fmt.Println("Error while updating series for the book:", err)
	}
}
