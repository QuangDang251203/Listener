package dto

type EventFilter struct {
	Contract  string
	Topic0    string
	TxHash    string
	FromBlock *int64
	ToBlock   *int64
	Limit     int
	Offset    int
	SortDesc  bool // true => block_number desc
}
