package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeaderParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	host, _:= headers.Get("host")
	assert.Equal(t, "localhost:42069", host)
	assert.Equal(t, 25, n)
	assert.True(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	//Additional TestCase - 
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nFooFoo:   BarBar\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	host, _= headers.Get("host")
	assert.Equal(t, "localhost:42069", host)
	foofoo, _:= headers.Get("FooFoo")
	assert.Equal(t, "BarBar", foofoo)
	missingkey, _:= headers.Get("MissingKey")
	assert.Equal(t, "", missingkey)
	assert.Equal(t, 41, n)
	assert.False(t, done)


	// Test: Special Characters test case
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	//Appending duplicate headers
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nHost: localhost:42069\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	host, _ = headers.Get("HOST")
	assert.Equal(t, "localhost:42069,localhost:42069", host)
	assert.False(t, done)
}
