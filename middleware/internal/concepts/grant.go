package concepts

type Grant struct {
	ReadsLeft *int   `json:"reads_left"`
	Until     *int64 `json:"until"`
}
