package trapdoor

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const TrapdoorEndpont = "trapdoor"

type Trapdoor struct {
	baseURL string
	db      map[string]string
	mux     *http.ServeMux
}

type TrapdoorOption func(td *Trapdoor)

func (td *Trapdoor) ServeHTTP(w http.ResponseWriter, r *http.Request) {}

func NewTrapdoor(baseUrl string, options ...TrapdoorOption) (*Trapdoor, error) {
	tdUrl, err := url.JoinPath(baseUrl, "trapdoor")
	if err != nil {
		return nil, err
	}

	trapdoor := &Trapdoor{
		baseURL: tdUrl,
		db:      make(map[string]string),
	}

	for _, option := range options {
		option(trapdoor)
	}

	return trapdoor, nil
}

func WithServeMux(mux *http.ServeMux) TrapdoorOption {
	return func(td *Trapdoor) {
		td.mux = mux
		td.setEndpointHandlers()
	}
}

func (td *Trapdoor) handlerHome(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (td *Trapdoor) Mux(mux *http.ServeMux) {
	td.mux = mux
	td.setEndpointHandlers()
}

func (td *Trapdoor) setEndpointHandlers() {
	td.mux.HandleFunc("GET /trapdoor/", td.handlerHome)
	td.mux.HandleFunc("POST /trapdoor/shorten", td.handlerShortenURL)
	td.mux.HandleFunc("GET /trapdoor/{short}", td.handlerRedirector)
	td.mux.HandleFunc("GET /trapdoor/urls", td.handlerGetURLs)
}

func (td *Trapdoor) handlerGetURLs(w http.ResponseWriter, r *http.Request) {
	urls := make([]string, 0)
	for key, value := range td.db {
		urls = append(urls, fmt.Sprintf("%s : %v", key, value))
	}

	for _, s := range urls {
		fmt.Println(s)
	}
	w.WriteHeader(200)
	w.Header().Set("Content-Type", "text")
	w.Write([]byte(strings.Join(urls, "\n")))
}

func (td *Trapdoor) handlerShortenURL(w http.ResponseWriter, r *http.Request) {
	longUrl := r.FormValue("url")
	aliasUrl := r.FormValue("shortName")
	shortURL, err := td.ShortenURL(longUrl, aliasUrl)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("could not shorten url"))
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(shortURL))
}

func (td *Trapdoor) handlerRedirector(w http.ResponseWriter, r *http.Request) {
	longURL, err := td.GetLongURL(r.URL.String())
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("couldn't get longURL"))
		return
	}
	// TODO: add analytics stuff here
	http.Redirect(w, r, longURL, http.StatusTemporaryRedirect)
}

func (td *Trapdoor) hashURL(name string) (string, string) {
	hash := sha256.Sum256([]byte(name))
	hashStr := string(hash[:])
	_, ok := td.db[hashStr]
	if !ok {
		return name, hashStr
	}
	newName := name
	count := -1
	for ok {
		count++
		hash = sha256.Sum256([]byte(fmt.Sprintf("%s%d", newName, count)))
		hashStr = string(hash[:])
		_, ok = td.db[hashStr]
	}
	return fmt.Sprintf("%s%d", newName, count), hashStr
}

func (td *Trapdoor) ShortenURL(longUrl, shortName string) (string, error) {
	// TODO:
	// - shortName validation
	// - collision handling - should not return an error if name exists, it
	// 		should just iterate and make another version
	// - hashing the shortName for db lookup
	// - have it look in an actual libsql db
	if shortName == "" {
		return "", fmt.Errorf("must provide url alias") // for now
	}

	validName, hash := td.hashURL(shortName)
	shortNameUrl, err := url.JoinPath(td.baseURL, validName)
	if err != nil {
		return "", fmt.Errorf("error joining short name to path")
	}
	td.db[hash] = longUrl
	return shortNameUrl, nil
}

func (td *Trapdoor) GetLongURL(shortNameUrl string) (string, error) {
	// TODO:
	// -
	parsedUrl, err := url.Parse(shortNameUrl)
	if err != nil {
		return "", err
	}

	splitPath := strings.Split(parsedUrl.Path, "/")
	if len(splitPath) == 0 {
		return "", fmt.Errorf("malformed short url name")
	}
	shortName := splitPath[len(splitPath)-1]

	hash := sha256.Sum256([]byte(shortName))
	hashStr := string(hash[:])

	longUrl, ok := td.db[hashStr]
	if !ok {
		return "", fmt.Errorf("short name does not exist: %s", shortName)
	}
	return longUrl, nil
}
