package repositories

import (
	"database/sql"
	"log"
	"myWebScrapper/src/internal/db"
	"myWebScrapper/src/internal/model"
)

func CreateGenre(genre model.Genre) int64 {
	insertQuery := "INSERT INTO genres(name) VALUES (?)"
	insertResult, _ := db.DB.Exec(insertQuery, genre.Name)
	internalGenreId, _ := insertResult.LastInsertId()

	return internalGenreId
}

func BindGenreToExternalLib(genreToExternalLibBinding model.GenreToExternalLib) {
	insertQuery := "INSERT INTO genres_to_external_libs(internal_genre_id, external_genre_id, external_lib_id) VALUES (?,?,?)"
	_, err := db.DB.Exec(
		insertQuery,
		genreToExternalLibBinding.InternalGenreId,
		genreToExternalLibBinding.ExternalGenreId,
		genreToExternalLibBinding.ExternalLibId,
	)

	if err != nil {
		log.Fatal("Error binding genre to external lib:", err)
	}
}

func GetInternalGenreIdByExternalId(externalGenreId string, externalLibraryId int) (int64, bool) {
	var internalGenreId int64

	query := "SELECT internal_genre_id FROM genres_to_external_libs WHERE external_genre_id = ? AND external_lib_id = ?"
	result := db.DB.QueryRow(query, externalGenreId, externalLibraryId)
	scanErr := result.Scan(&internalGenreId)

	if scanErr == sql.ErrNoRows {
		return -1, true
	}

	return internalGenreId, false
}
