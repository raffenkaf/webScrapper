package repositories

import (
	"fmt"
	"myWebScrapper/internal/db"
	"myWebScrapper/internal/model"
)

func CreateBookExternalScore(score model.BookExternalScore) {
	insertQuery := "INSERT INTO books_external_scores (book_id, score, external_lib_id) VALUES (?, ?, ?) " +
		"ON DUPLICATE KEY UPDATE score = VALUES (score)"

	_, err := db.DB.Exec(
		insertQuery,
		score.BookId,
		score.Score,
		score.ExternalLibId,
	)

	if err != nil {
		fmt.Println("Error while inserting average score:", err)
	}
}
