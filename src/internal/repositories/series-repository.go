package repositories

import (
	"database/sql"
	"myWebScrapper/src/internal/db"
	"myWebScrapper/src/internal/model"
)

func CreateSeries(series model.Series) int64 {
	insertQuery := "INSERT INTO series(name) VALUES (?)"
	insertResult, _ := db.DB.Exec(insertQuery, series.Name)
	internalSeriesId, err := insertResult.LastInsertId()

	if err != nil {
		panic(err)
	}

	return internalSeriesId
}

func GetInternalSeriesIdByExternalId(externalSeriesId string, externalLibraryId int) (int64, bool) {
	var internalSeriesId int64

	query := "SELECT internal_series_id FROM series_to_external_libs WHERE external_series_id = ? AND external_lib_id = ?"
	result := db.DB.QueryRow(query, externalSeriesId, externalLibraryId)
	scanErr := result.Scan(&internalSeriesId)

	if scanErr == sql.ErrNoRows {
		return -1, true
	}

	return internalSeriesId, false

}

func BindSeriesToExternalLib(seriesToExternalLibBinding model.SeriesToExternalLib) {
	insertQuery := "INSERT INTO series_to_external_libs(internal_series_id, external_series_id, external_lib_id) VALUES (?,?,?)"
	_, err := db.DB.Exec(
		insertQuery,
		seriesToExternalLibBinding.InternalSeriesId,
		seriesToExternalLibBinding.ExternalSeriesId,
		seriesToExternalLibBinding.ExternalLibId,
	)

	if err != nil {
		panic(err)
	}
}
