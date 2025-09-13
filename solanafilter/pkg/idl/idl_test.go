package idl

import (
	"os"
	"testing"

	"github.com/goccy/go-json"

	"github.com/stretchr/testify/assert"
)

func TestIdlParseJupiter(t *testing.T) {
	f, err := os.Open("./contracts/jupiterV6.json")
	assert.NoError(t, err)
	t.Cleanup(func() {
		f.Close()
	})

	jupiterIDL := IDL{}

	err = json.NewDecoder(f).Decode(&jupiterIDL)
	assert.NoError(t, err)

	t.Logf("IDL: %+v", jupiterIDL)
}
