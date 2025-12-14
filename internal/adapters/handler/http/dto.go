package http

type RequestUrl struct {
	OriginalUrl string `json:"original_url" bindign:"required"`
}

type ResponseUrl struct {
	UrlID       int64  `json:"url_id"`
	OriginalUrl string `json:"original_url"`
	ShortUrl    string `json:"short_url"`
}
