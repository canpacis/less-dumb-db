package db_test

import (
	"fmt"
	"log"
	"testing"

	db "github.com/canpacis/less-dumb-db"
)

type User struct {
	ID   db.RID
	Name string
	Age  uint8
}

func (u *User) GetID() db.RID {
	return u.ID
}

func (u *User) SetID(id db.RID) {
	u.ID = id
}

func TestTable(t *testing.T) {
	pool, err := db.NewPagePool("data.bin", 64)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	heap := db.NewHeap(pool)

	users := db.NewTable[*User](heap)

	user := &User{ID: db.Record(0, 0)}
	fmt.Println(users.Select(user))
	fmt.Println(user)
}
