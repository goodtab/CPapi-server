package search_dao

type TimeRangeFilter struct {
	Filter        bool
	FromTimeStamp int64
	ToTimeStamp   int64
}
