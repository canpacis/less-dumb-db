package db

import (
	"encoding/binary"
	"fmt"
	"io"
	"sync"
)

type PageID uint16

const PAGE_SIZE = 4096

type PageType uint16

const (
	EmptyPage = PageType(iota)
	DataPage
)

const PAGE_HEADER_SIZE = 2

type Page struct {
	mu     sync.RWMutex
	writen int
	readn  int

	ID       PageID
	Data     [PAGE_SIZE]byte
	PinCount int32
	IsDirty  bool
}

func (p *Page) Type() PageType {
	return PageType(binary.LittleEndian.Uint16(p.Data[0:2]))
}

func (p *Page) SetType(typ PageType) {
	binary.LittleEndian.PutUint16(p.Data[0:2], uint16(typ))
}

func (p *Page) Write(b []byte) (int, error) {
	n := copy(p.Data[p.writen:], b)
	p.writen += n
	return n, nil
}

func (p *Page) Read(b []byte) (int, error) {
	n := copy(b, p.Data[p.readn:])
	p.readn += n
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}

func NewPage(id PageID) *Page {
	return &Page{ID: id, writen: PAGE_HEADER_SIZE, readn: PAGE_HEADER_SIZE}
}

const SLOT_SIZE = 4

type Slot uint32

func (s Slot) Offset() uint16 {
	return uint16(s >> 16)
}

func (s Slot) Len() uint16 {
	return uint16(s & 0x0000FFFF)
}

func (s *Slot) Set(offset, length uint16) {
	*s = Slot(uint32(offset)<<16 | uint32(length))
}

func (s Slot) String() string {
	return fmt.Sprintf("Offset: %d, Length: %d", s.Offset(), s.Len())
}

const SLOTTED_PAGE_HEADER_SIZE = 6

type SlottedPage struct {
	*Page
}

func (sp *SlottedPage) SlotCount() uint16 {
	return binary.LittleEndian.Uint16(sp.Data[2:4])
}

func (sp *SlottedPage) SetSlotCount(n uint16) {
	binary.LittleEndian.PutUint16(sp.Data[2:4], n)
}

func (sp *SlottedPage) FreePointer() uint16 {
	return binary.LittleEndian.Uint16(sp.Data[4:6])
}

func (sp *SlottedPage) SetFreePointer(ptr uint16) {
	binary.LittleEndian.PutUint16(sp.Data[4:6], ptr)
}

func (sp *SlottedPage) SetSlot(idx uint16, slot Slot) {
	offset := SLOTTED_PAGE_HEADER_SIZE + idx*SLOT_SIZE
	binary.LittleEndian.PutUint32(sp.Data[offset:offset+SLOT_SIZE], uint32(slot))
}

func (sp *SlottedPage) GetSlot(idx uint16) Slot {
	offset := SLOTTED_PAGE_HEADER_SIZE + idx*SLOT_SIZE
	return Slot(binary.LittleEndian.Uint32(sp.Data[offset : offset+SLOT_SIZE]))
}

func (sp *SlottedPage) FreeSpace() int {
	slots := sp.SlotCount()
	free := sp.FreePointer()
	return int(free - (SLOTTED_PAGE_HEADER_SIZE + slots*SLOT_SIZE))
}

func (sp *SlottedPage) InsertData(data []byte) (uint16, error) {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	length := uint16(len(data))
	slots := sp.SlotCount()
	free := sp.FreePointer()

	required := SLOT_SIZE + length
	end := SLOTTED_PAGE_HEADER_SIZE + (slots+1)*SLOT_SIZE
	if end+required > free {
		return 0, fmt.Errorf("failed to insert in slotted page: %w", ErrInsufficientSpace)
	}

	pointer := free - length
	copy(sp.Data[pointer:], data)

	var slot Slot
	slot.Set(pointer, length)
	sp.SetSlot(slots, slot)
	sp.SetSlotCount(slots + 1)
	sp.SetFreePointer(pointer)
	sp.IsDirty = true

	return slots, nil
}

func (sp *SlottedPage) GetData(id uint16) ([]byte, error) {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	if id >= sp.SlotCount() {
		return nil, fmt.Errorf("failed to get record: %w", ErrInvalidSlotID)
	}
	slot := sp.GetSlot(id)
	length := slot.Len()
	offset := slot.Offset()

	if length == 0 {
		return nil, fmt.Errorf("failed to get record: %w", ErrDataDeleted)
	}

	result := make([]byte, length)
	copy(result, sp.Data[offset:offset+length])
	return result, nil
}

func (sp *SlottedPage) UpdateData(id uint16, data []byte) error {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	if id >= sp.SlotCount() {
		return fmt.Errorf("failed to update record: %w", ErrInvalidSlotID)
	}
	slot := sp.GetSlot(id)
	length := slot.Len()
	offset := slot.Offset()

	if length == 0 {
		return fmt.Errorf("failed to update record: %w", ErrDataDeleted)
	}

	newLength := uint16(len(data))
	if newLength <= length {
		copy(sp.Data[offset:offset+newLength], data)
		slot.Set(offset, newLength)
	} else {
		// TODO: Defragment here
		slots := sp.SlotCount()
		free := sp.FreePointer()
		required := SLOT_SIZE + newLength
		end := SLOTTED_PAGE_HEADER_SIZE + (slots+1)*SLOT_SIZE
		if end+required > free {
			return fmt.Errorf("failed to update record: %w", ErrInsufficientSpace)
		}
		pointer := free - newLength
		copy(sp.Data[pointer:], data)
		slot.Set(pointer, newLength)
		sp.SetFreePointer(pointer)
		sp.IsDirty = true
	}
	return nil
}

func (sp *SlottedPage) DeleteData(id uint16) error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if id >= sp.SlotCount() {
		return fmt.Errorf("failed to delete record: %w", ErrInvalidSlotID)
	}
	slot := sp.GetSlot(id)
	slot.Set(slot.Offset(), 0)
	return nil
}

func (sp *SlottedPage) Defragment() error {
	page := NewSlottedPage(sp.ID)

	for i := range sp.SlotCount() {
		data, err := sp.GetData(i)
		if err != nil {
			return err
		}
		slot := sp.GetSlot(i)
		if slot.Len() != 0 {
			if _, err := page.InsertData(data); err != nil {
				return err
			}
		}
	}

	sp.Page = page.Page
	return nil
}

func NewSlottedPage(id PageID) *SlottedPage {
	page := &SlottedPage{
		Page: NewPage(id),
	}
	page.SetType(DataPage)
	page.SetSlotCount(0)
	page.SetFreePointer(PAGE_SIZE)
	return page
}

func SlottedPageFrom(p *Page) *SlottedPage {
	return &SlottedPage{Page: p}
}
