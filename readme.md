# less-dumb-db

A database that's trying its best.

## What is this?

This is a simple database written in Go by someone who read half a database textbook and thought "how hard could it be?" Spoiler: it was harder than expected, but here we are.

## The Journey

### Step 1: Pages (The Foundation of Broken Dreams)

Every database needs pages. I've got 4KB pages because that's what the cool databases use. Each page has a type (empty or data), and I pretend to know what I'm doing with binary encoding.

The `Page` struct can read and write bytes. Sometimes it even does this correctly.

### Step 2: Slotted Pages (Because Regular Pages Were Too Easy)

Regular pages were working fine, but I got ambitious. Slotted pages let you store multiple records in a single page by keeping track of slots and offsets. There's a free space pointer that moves backward while the slot array grows forward. When they meet in the middle, you're out of space.

I even wrote a defragmentation function. It probably works.

### Step 3: The Page Pool (Memory Management Sounds Hard)

You can't just load every page into memory (apparently), so I made a page pool with LRU eviction. It uses a linked list I wrote myself because... well, I was already in too deep at this point.

Pages have pin counts to prevent them from being evicted while you're using them. Unpinning pages is very important. I definitely remember to do this every time.

### Step 4: The Heap (Where Data Goes to Live)

The heap file manages inserting, updating, and retrieving records. It finds pages with free space, or creates new ones when needed. Records get a RID (Record ID) that packs the page ID and slot ID into a single uint32. Very clever. Very prone to off-by-one errors.

### Step 5: Tables (Almost Like a Real Database)

Tables wrap the heap and add the ability to work with actual Go structs. I use `encoding/gob` because writing a proper serialization layer sounded like a lot of work. Your structs need to implement the `Model` interface, which means they need `GetID()` and `SetID()` methods.

Insert and Select work. Update probably works if you squint. Delete is a TODO for "later."

### Step 6: B-Trees (Ambition Strikes Again)

There's a `btree.go` file with 10 lines of code. It represents my dreams of implementing indexes. One day I'll finish this. One day.

## Features

- Stores data
- Retrieves some of that data
- Uses pages (the fundamental unit of database storage)
- Has a pooling system (technically)
- Supports generic types (I'm modern)
- Thread-safe (mostly)
- Crashes less often than you'd expect

## What's Missing

- Indexes (see: incomplete B-tree)
- Transactions
- Concurrency control beyond some mutexes
- Query language (SQL is for people with more time)
- Delete operations (I prefer optimistic storage)
- Defragmentation that's actually tested
- Confidence

## Usage

```go
// Open a page pool
pool, err := db.NewPagePool("data.bin", 64)
if err != nil {
  panic("I tried")
}
defer pool.Close()

// Create a heap
heap := db.NewHeap(pool)

// Create a table
type User struct {
  ID   db.RID
  Name string
  Age  uint8
}

func (u *User) GetID() db.RID { return u.ID }
func (u *User) SetID(id db.RID) { u.ID = id }

users := db.NewTable[*User](heap)

// Insert a user
user := &User{Name: "Alice", Age: 30}
err = users.Insert(user)
// user.ID is now populated

// Select a user
retrieved := &User{ID: user.ID}
err = users.Select(retrieved)
// retrieved now has Alice's data (hopefully)
```

## Error Handling

I have a whole file dedicated to errors (`error.go`). Here are some of my favorites:

- `ErrInsufficientSpace` - You ran out of room. Classic.
- `ErrDataDeleted` - That data is gone. Sorry.
- `ErrPageNotPinned` - You tried to unpin a page that wasn't pinned. Bold move.
- `ErrPageIsPinned` - You tried to evict a page that's still in use. Nice try.

## Architecture Decisions

**Q: Why 4KB pages?**  
A: Because that's what PostgreSQL uses and I'm not about to argue with PostgreSQL.

**Q: Why LRU eviction?**  
A: It's simple and doesn't require reading more of that database textbook.

**Q: Why gob encoding?**  
A: Because writing a proper serialization layer sounded hard and gob is already there.

**Q: Why not just use SQLite?**  
A: That's... actually a really good question.

---

*"It works on my machine."* - The Developer, probably