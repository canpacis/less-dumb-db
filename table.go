package db

import (
	"bytes"
	"encoding/gob"
)

type Tuple[T any] struct {
	value T
}

func (t *Tuple[T]) MarshalBinary() ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := gob.NewEncoder(buf).Encode(t.value); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (t *Tuple[T]) UnmarshalBinary(p []byte) error {
	buf := bytes.NewBuffer(p)
	return gob.NewDecoder(buf).Decode(&t.value)
}

type Model interface {
	GetID() RID
	SetID(RID)
}

type Table[T Model] struct {
	heap *Heap
}

func (t *Table[T]) Insert(v T) error {
	rid, err := t.heap.Insert(&Tuple[T]{value: v})
	if err != nil {
		return err
	}
	v.SetID(rid)
	return nil
}

func (t *Table[T]) Select(v T) error {
	return t.heap.Get(v.GetID(), &Tuple[T]{value: v})
}

func NewTable[T Model](heap *Heap) *Table[T] {
	var zero T
	gob.Register(zero)
	return &Table[T]{
		heap: heap,
	}
}
