package field

// ContentRelationship is a Prismic content relationship field:
// a link to another document with optionally fetched Data of type T.
type ContentRelationship[T any] struct {
	Link
	FirstPublicationDate Timestamp `json:"first_publication_date"`
	LastPublicationDate  Timestamp `json:"last_publication_date"`
	Data                 T         `json:"data"`
}
