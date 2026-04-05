package database

import(
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewDB_Error(t *testing.T) {
    db, err := New("postgres://invalid:url")
    if err == nil {
        defer db.Close()
    }
    assert.Error(t, err) 
}
