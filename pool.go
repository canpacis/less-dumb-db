package db

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sync"
)

type PoolFile interface {
	io.ReaderAt
	io.WriterAt
}

type PagePool struct {
	mu    sync.RWMutex
	file  PoolFile
	size  int
	pages map[PageID]*Page
	list  *LinkedList[PageID]
	next  PageID
}

func (p *PagePool) Set(id PageID, page *Page) {
	p.pages[id] = page
	p.AccessPage(id)
}

func (p *PagePool) AccessPage(id PageID) {
	p.list.Remove(id)
	p.list.PushFront(id)
}

func (p *PagePool) NewPage(slotted bool) (*Page, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.pages) >= p.size {
		last, found := p.list.Last()
		if !found {
			return nil, fmt.Errorf("failed to create a new page: %w", ErrInsufficientSpace)
		}
		if err := p.Evict(last); err != nil {
			return nil, fmt.Errorf("failed to create a new page: %w: %w", ErrInsufficientSpace, err)
		}
	}

	id := p.next
	p.next++

	page := NewPage(id)
	if slotted {
		page = NewSlottedPage(page.ID).Page
	}
	p.Set(id, page)
	page.PinCount = 1

	return page, nil
}

func (p *PagePool) FetchPage(id PageID) (*Page, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if page, exists := p.pages[id]; exists {
		page.PinCount++
		p.AccessPage(id)
		return page, nil
	}

	page := NewPage(id)
	if _, err := p.file.ReadAt(page.Data[:], int64(id*PAGE_SIZE)); err != nil {
		return nil, fmt.Errorf("failed to fetch page: %w", err)
	}
	p.Set(id, page)
	page.PinCount++
	return page, nil
}

func (p *PagePool) UnpinPage(id PageID, dirty bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	page, exists := p.pages[id]
	if !exists {
		return fmt.Errorf("failed to unpin page: %w: %d", ErrPageNotFound, id)
	}
	if page.PinCount <= 0 {
		return fmt.Errorf("failed to unpin page: %w: %d", ErrPageNotPinned, id)
	}

	page.PinCount--
	if dirty {
		page.IsDirty = true
	}
	return nil
}

func (p *PagePool) Evict(id PageID) error {
	page, exists := p.pages[id]
	if !exists {
		return fmt.Errorf("failed to evict page: %w: %d", ErrPageNotFound, id)
	}
	if page.PinCount > 0 {
		return fmt.Errorf("failed to evict page: %w: %d", ErrPageIsPinned, id)
	}

	p.list.Remove(id)
	delete(p.pages, id)
	if page.IsDirty {
		if err := p.FlushPage(id); err != nil {
			return err
		}
	}
	return nil
}

func (p *PagePool) FlushPage(id PageID) error {
	page, exists := p.pages[id]
	if !exists {
		return fmt.Errorf("failed to flush page: %w: %d", ErrPageNotFound, id)
	}
	_, err := p.file.WriteAt(page.Data[:], int64(page.ID)*PAGE_SIZE)
	if err != nil {
		return fmt.Errorf("failed to flush page: %w", err)
	}
	return nil
}

func (p *PagePool) Flush() error {
	for id := range p.pages {
		// Force remove all handlers
		p.pages[id].PinCount = 0
		if err := p.FlushPage(id); err != nil {
			return fmt.Errorf("failed to flush pool: %w", err)
		}
	}
	truncater, ok := p.file.(interface{ Truncate(int64) error })
	if ok {
		if err := truncater.Truncate(int64(len(p.pages) * PAGE_SIZE)); err != nil {
			return fmt.Errorf("failed to flush pool: %w", err)
		}
	}

	return nil
}

func (p *PagePool) FreeSpace(id PageID) int {
	page, exists := p.pages[id]
	if page.Type() != DataPage {
		return -1
	}
	if exists {
		return SlottedPageFrom(page).FreeSpace()
	}

	offset := id * PAGE_SIZE
	buf := make([]byte, 6)
	if _, err := p.file.ReadAt(buf, int64(offset)); err != nil {
		return 0
	}

	typ := binary.LittleEndian.Uint16(buf[0:2])
	if PageType(typ) != DataPage {
		return -1
	}
	slots := binary.LittleEndian.Uint16(buf[2:4])
	free := binary.LittleEndian.Uint16(buf[4:6])
	return int(free - (SLOTTED_PAGE_HEADER_SIZE + slots*SLOT_SIZE))
}

func (p *PagePool) Close() error {
	if err := p.Flush(); err != nil {
		return err
	}

	closer, ok := p.file.(io.Closer)
	if ok {
		return closer.Close()
	}
	return nil
}

func NewPagePool(source string, size int) (*PagePool, error) {
	file, err := os.OpenFile(source, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	fileSize := info.Size()
	if fileSize%PAGE_SIZE != 0 {
		return nil, ErrInvalidArchive
	}
	var next PageID
	if fileSize != 0 {
		next = PageID(fileSize / PAGE_SIZE)
	}

	return &PagePool{
		size:  size,
		file:  file,
		list:  NewLinkedList[PageID](),
		pages: make(map[PageID]*Page),
		next:  next,
	}, nil
}
