package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/magiconair/properties/assert"
	"github.com/stretchr/testify/require"
)

func TestReadURLs(t *testing.T) {
	content := `
https://google.com
https://counting.to/
`
	path := t.TempDir() + "/urls.txt"

	err := os.WriteFile(path, []byte(content), 0644)
	require.NoError(t, err)

	urls, err := readURLs(path)
	require.NoError(t, err)

	assert.Equal(t, []string{
		"https://google.com",
		"https://counting.to/",
	}, urls)
}

func TestCheckURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	status, err := checkURL(server.URL)

	require.NoError(t, err)
	assert.Equal(t, "200 OK", status)
}
