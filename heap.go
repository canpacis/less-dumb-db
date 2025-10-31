package db

import (
	"encoding"
	"fmt"
)

type RID uint32

func (id RID) PageID() PageID {
	return PageID(id >> 16)
}

func (id RID) SlotID() uint16 {
	return uint16(id & 0x0000FFFF)
}

func (id *RID) Set(page PageID, slot uint16) {
	*id = RID(uint32(page)<<16 | uint32(slot))
}

func (id RID) String() string {
	return fmt.Sprintf("PageID: %d, SlotID: %d", id.PageID(), id.SlotID())
}

func Record(page PageID, slot uint16) RID {
	var rid RID
	rid.Set(page, slot)
	return rid
}

type Heap struct {
	pool *PagePool
}

func (h *Heap) Insert(value encoding.BinaryMarshaler) (RID, error) {
	data, err := value.MarshalBinary()
	if err != nil {
		return 0, fmt.Errorf("failed to insert into heap: %w", err)
	}

	id, err := h.FindSlottedPage(len(data))
	if err != nil {
		return 0, fmt.Errorf("failed to insert into heap: %w", err)
	}

	page, err := h.pool.FetchPage(id)
	if err != nil {
		return 0, fmt.Errorf("failed to insert into heap: %w", err)
	}

	slotted := SlottedPageFrom(page)
	slot, err := slotted.InsertData(data)
	if err != nil {
		h.pool.UnpinPage(page.ID, false)
		return 0, fmt.Errorf("failed to insert into heap: %w", err)
	}
	h.pool.UnpinPage(page.ID, true)
	return Record(page.ID, slot), nil
}

func (h *Heap) Update(id RID, value encoding.BinaryMarshaler) error {
	pid := id.PageID()
	sid := id.SlotID()
	page, err := h.pool.FetchPage(pid)
	if err != nil {
		return err
	}
	var dirty bool
	defer func() {
		h.pool.UnpinPage(pid, dirty)
	}()

	sp := SlottedPageFrom(page)
	data, err := value.MarshalBinary()
	if err != nil {
		return fmt.Errorf("failed to update heap: %w", err)
	}
	if err := sp.UpdateData(sid, data); err != nil {
		return err
	}

	dirty = true
	return nil
}

func (h *Heap) Get(id RID, value encoding.BinaryUnmarshaler) error {
	pid := id.PageID()
	sid := id.SlotID()
	page, err := h.pool.FetchPage(pid)
	if err != nil {
		return err
	}
	defer h.pool.UnpinPage(pid, false)

	data, err := SlottedPageFrom(page).GetData(sid)
	if err != nil {
		return err
	}
	return value.UnmarshalBinary(data)
}

func (h *Heap) FindSlottedPage(n int) (PageID, error) {
	for i := range h.pool.next {
		space := h.pool.FreeSpace(i)
		if space >= n {
			return i, nil
		}
	}
	page, err := h.pool.NewPage(true)
	if err != nil {
		return 0, err
	}
	h.pool.UnpinPage(page.ID, false)
	return page.ID, nil
}

func NewHeap(pool *PagePool) *Heap {
	return &Heap{
		pool: pool,
	}
}
