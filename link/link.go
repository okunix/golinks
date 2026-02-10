package link

import "time"

type Link struct {
	Id          int64
	Name        string
	Slug        string
	Address     string
	CreatedAt   time.Time
	Visits      int64
	LatestVisit *time.Time
}
