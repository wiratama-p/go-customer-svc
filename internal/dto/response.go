package dto

type Response[T any] struct {
	Code   int16  `json:"code"`
	Status string `json:"status"`
	Data   *T     `json:"data"`
	Error  string `json:"error"`
}
