package trapdoor

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrapdoor(t *testing.T) {
	td, err := NewTrapdoor("http://localhost:8080/")
	if err != nil {
		t.Error(err)
	}
	longUrl := "http://localhost:8080/this/is/a/long/url?name=somelongassname"

	shortUrl, err := td.ShortenURL(longUrl, "short")
	assert.NoError(t, err)
	require.Equal(t, "http://localhost:8080/"+TrapdoorEndpont+"/short", shortUrl)

	getLongUrl, err := td.GetLongURL(shortUrl)
	assert.NoError(t, err)
	require.Equal(t, longUrl, getLongUrl)

	name := "myShortURL"
	name1, err := td.ShortenURL(longUrl, name)
	name2, err := td.ShortenURL(longUrl, name)
	name3, err := td.ShortenURL(longUrl, name)
	name4, err := td.ShortenURL(longUrl, name)
	name5, err := td.ShortenURL(longUrl, name)

	assert.NoError(t, err)

	require.Equal(t, "http://localhost:8080/trapdoor/"+name, name1)
	require.Equal(t, "http://localhost:8080/trapdoor/"+name+"0", name2)
	require.Equal(t, "http://localhost:8080/trapdoor/"+name+"1", name3)
	require.Equal(t, "http://localhost:8080/trapdoor/"+name+"2", name4)
	require.Equal(t, "http://localhost:8080/trapdoor/"+name+"3", name5)

	nameLong, _ := td.GetLongURL(name5)

	require.Equal(t, longUrl, nameLong)
}
