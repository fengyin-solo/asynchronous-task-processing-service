package model

type PayloadBatch struct {
	ID   string
	Body []byte
}

func (b PayloadBatch) Clone() PayloadBatch { return b }
