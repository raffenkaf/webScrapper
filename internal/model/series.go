package model

type Series struct {
	Id   int
	Name string
}

type SeriesToExternalLib struct {
	Id               int
	InternalSeriesId int64
	ExternalSeriesId string
	ExternalLibId    int
}
