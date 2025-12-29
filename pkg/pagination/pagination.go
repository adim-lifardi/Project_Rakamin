package pagination

type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func Normalize(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}

func MetaFrom(total, page, limit int) Meta {
	totalPages := (total + limit - 1) / limit
	return Meta{Total: total, Page: page, Limit: limit, TotalPages: totalPages}
}
