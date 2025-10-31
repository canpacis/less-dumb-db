package db

import "errors"

var ErrInvalidArchive = errors.New("invalid archive")
var ErrInsufficientSpace = errors.New("insufficient space")
var ErrInvalidSlotID = errors.New("invalid slot id")
var ErrDataDeleted = errors.New("data deleted")
var ErrPageNotFound = errors.New("page not found")
var ErrPageNotPinned = errors.New("page not pinned")
var ErrPageIsPinned = errors.New("page is pinned")
