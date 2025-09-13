package response

// Doc представляет структуру документа
type Doc struct {
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	Status    *string `json:"status"`
	Comment   string  `json:"comment"`
	PageCount int     `json:"page_count"`
	Icon      string  `json:"icon"`
}
