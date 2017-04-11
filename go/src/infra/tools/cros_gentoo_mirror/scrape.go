package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/context"
	"golang.org/x/net/html"

	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/sync/parallel"
)

// RemoteFile represents a scraped remote file.
type RemoteFile struct {
	Name     string
	URL      *url.URL
	Modified time.Time
	Size     string
	IsDir    bool

	scraper *Scraper
}

func (rf *RemoteFile) String() string {
	if rf.IsDir {
		return fmt.Sprintf("Dir(%s)[%s]", rf.Name, rf.URL)
	}
	return fmt.Sprintf("File(%s size=%s mod=%s)[%s]", rf.Name, rf.Size, rf.Modified, rf.URL)
}

// Open opens a connection to the remote file.
//
// On success, the caller is responsible for closing the returned ReadCloser.
func (rf *RemoteFile) Open(c context.Context) (io.ReadCloser, error) {
	resp, err := rf.scraper.client().Get(rf.URL.String())
	if err != nil {
		return nil, errors.Annotate(err).Reason("failed to GET: %(url)s").
			D("url", rf.URL.String()).
			Err()
	}
	return resp.Body, nil
}

// ScraperCallback is the callback used by a Scraper's Walk method.
//
// The callback is invoked with
type ScraperCallback func(base string, files []*RemoteFile) error

// Scraper scrapes a Gentoo mirror URL and identifies all files and directories
// underneath of it.
type Scraper struct {
	URL     *url.URL
	Workers int
	Client  *http.Client

	seenLock sync.Mutex
	seen     map[string]struct{}
}

type scraperIndex struct {
	subdirs []*RemoteFile
	files   []*RemoteFile
}

// Reset resets a Scraper's state.
func (s *Scraper) Reset() {
	s.seenLock.Lock()
	defer s.seenLock.Unlock()
	s.seen = nil
}

func (s *Scraper) visit(u *url.URL) bool {
	s.seenLock.Lock()
	defer s.seenLock.Unlock()

	if s.seen == nil {
		s.seen = make(map[string]struct{})
	}
	if _, ok := s.seen[u.String()]; ok {
		return true
	}
	s.seen[u.String()] = struct{}{}
	return false
}

// Walk recursively walks the files starting from s's URL. For each directory
// with files encountered, Walk invokes cb with those files.
func (s *Scraper) Walk(c context.Context, cb ScraperCallback) error {
	workers := s.Workers
	if workers <= 0 {
		workers = 1
	}

	return parallel.RunMulti(c, s.Workers, func(mr parallel.MultiRunner) error {
		return s.walkIndex(c, mr, s.URL, "", cb)
	})
}

func (s *Scraper) walkIndex(c context.Context, mr parallel.MultiRunner, u *url.URL, rel string, cb ScraperCallback) error {
	logging.Debugf(c, "Walking index (rel=%s) at: %s", rel, u)

	// Avoid infinite recursion.
	if s.visit(u) {
		logging.Warningf(c, "Skipping duplicate scraping destination: %s", u)
		return nil
	}

	idx, err := s.loadIndex(c, u)
	if err != nil {
		return errors.Annotate(err).Reason("failed to load index: %(url)s").
			D("url", u.String()).
			Err()
	}
	logging.Debugf(c, "Loaded index with %d subdirector(y|ies) and %d file(s).", len(idx.subdirs), len(idx.files))

	return mr.RunMulti(func(workC chan<- func() error) {
		// Dispatch callback for this directory.
		if len(idx.files) > 0 {
			workC <- func() error {
				return cb(rel, idx.files)
			}
		}

		// Crawl each subdirectory.
		for _, sub := range idx.subdirs {
			sub := sub
			workC <- func() error {
				return s.walkIndex(c, mr, sub.URL, rel+"/"+sub.Name, cb)
			}
		}
	})
}

func (s *Scraper) client() *http.Client {
	c := s.Client
	if c == nil {
		c = http.DefaultClient
	}
	return c
}

func (s *Scraper) loadIndex(c context.Context, u *url.URL) (*scraperIndex, error) {
	logging.Debugf(c, "Loading index from: %s", u)

	// Generate a new request and bind to our Context.
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, errors.Annotate(err).Reason("failed to generate HTTP request").Err()
	}
	req = req.WithContext(c)

	res, err := s.client().Do(req)
	if err != nil {
		return nil, errors.Annotate(err).Reason("failed to fetch URL").Err()
	}
	if res.Body != nil {
		defer res.Body.Close()
	}
	if res.StatusCode != http.StatusOK {
		return nil, errors.Reason("invalid HTTP response code: %(code)d (%(str)s)").
			D("code", res.StatusCode).
			D("str", http.StatusText(res.StatusCode)).
			Err()
	}

	doc, err := html.Parse(res.Body)
	if err != nil {
		return nil, errors.Annotate(err).Reason("failed to parse HTML body").Err()
	}

	// Must be HTML DOCTYPE.
	if doc.Type != html.DocumentNode {
		return nil, errors.Reason("missing document node").
			D("type", doc.Type).
			D("data", doc.Data).
			Err()
	}
	docType := doc.FirstChild
	if docType == nil || docType.Type != html.DoctypeNode || docType.Data != "html" {
		return nil, errors.Reason("not an HTML document").
			D("node", docType).
			Err()
	}

	// Scan through nodes for:
	// <HTML> => <BODY> => <div:main> => <table> => <tbody>
	tableBody := findNode(doc,
		htmlElement("html"),
		htmlElementWithID("body", "gentoo"),
		htmlElementWithClass("div", "main"),
		htmlElement("table"),
		htmlElement("tbody"))
	if tableBody == nil {
		return nil, errors.New("could not find directory table body")
	}

	// Iterate through table rows and find <td> (rows). Ignore <th>.
	var idx scraperIndex
	tdIndex := 0
	for tr := tableBody.FirstChild; tr != nil; tr = tr.NextSibling {
		if tr.Type != html.ElementNode || strings.ToLower(tr.Data) != "tr" {
			continue
		}

		tdCols := findChildrenWith(tr, htmlElement("td"), 5)
		if len(tdCols) == 0 {
			// Skip row, is probably header.
			continue
		}
		curIdx := tdIndex
		tdIndex++

		rf, err := s.parseTableRow(tdCols, u)
		if err != nil {
			logging.WithError(err).Debugf(c, "Could not parse <td> #%d", curIdx)
			continue
		}

		if rf.IsDir {
			logging.Debugf(c, "Identified subdirectory: %s", rf)
			idx.subdirs = append(idx.subdirs, rf)
		} else {
			logging.Debugf(c, "Identified file: %s", rf)
			idx.files = append(idx.files, rf)
		}
	}

	return &idx, nil
}

func (s *Scraper) parseTableRow(cols []*html.Node, baseURL *url.URL) (*RemoteFile, error) {
	// Table consists of:
	// - Icon
	// - Name / Link (a href)
	// - Date
	// - Size or "-" for directory.
	// - Description
	if len(cols) != 5 {
		return nil, errors.Reason("unexpected number of columns (%(count)d)").
			D("count", len(cols)).
			Err()
	}

	link := findNode(cols[1], htmlElement("a"))
	if link == nil {
		return nil, errors.New("second column missing <a> tag")
	}
	linkHREF := getNodeAttr(link, "href")
	if linkHREF == "" {
		return nil, errors.New("second column <a> tag missing 'href'")
	}
	linkURL, err := url.Parse(linkHREF)
	if err != nil {
		return nil, errors.Annotate(err).Reason("failed to parse HREF into URL: %(href)s").
			D("href", linkHREF).
			Err()
	}
	linkText := strings.TrimRight(strings.TrimSpace(getNodeText(link)), "/")
	if linkText == "" {
		return nil, errors.New("second column <a> tag missing data")
	}
	if linkText == "Parent Directory" {
		return nil, errors.New("encountered parent directory link")
	}

	modified := strings.TrimSpace(getNodeText(cols[2]))
	if modified == "" {
		return nil, errors.New("third column missing time value")
	}
	t, err := time.Parse("2006-01-02 15:04", strings.TrimSpace(modified))
	if err != nil {
		return nil, errors.Annotate(err).Reason("failed to parse time string: %(value)s").
			D("value", modified).
			Err()
	}

	sizeOrDash := strings.TrimSpace(getNodeText(cols[3]))
	if sizeOrDash == "" {
		return nil, errors.New("fourth column missing size text")
	}
	isDir := false
	switch sizeOrDash {
	case "-", "":
		isDir = true
	}

	return &RemoteFile{
		Name:     linkText,
		URL:      baseURL.ResolveReference(linkURL),
		Modified: t.Add(-1 * time.Second), // Force round down.
		Size:     sizeOrDash,
		IsDir:    isDir,
		scraper:  s,
	}, nil
}

type nodeSelector func(*html.Node) bool

func findNode(node *html.Node, selectors ...nodeSelector) *html.Node {
	if node == nil {
		return nil
	}

MainLoop:
	for _, s := range selectors {
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			if s(c) {
				node = c
				continue MainLoop
			}
		}
		return nil
	}
	return node
}

func findChildrenWith(parent *html.Node, selector nodeSelector, sizeGuess int) []*html.Node {
	children := make([]*html.Node, 0, sizeGuess)
	for child := parent.FirstChild; child != nil; child = child.NextSibling {
		if selector(child) {
			children = append(children, child)
		}
	}
	return children
}

func htmlElement(name string) nodeSelector           { return htmlElementWithIDClass(name, "", "") }
func htmlElementWithID(name, id string) nodeSelector { return htmlElementWithIDClass(name, id, "") }
func htmlElementWithClass(name, class string) nodeSelector {
	return htmlElementWithIDClass(name, "", class)
}

func htmlElementWithIDClass(name, id, class string) nodeSelector {
	name = strings.ToLower(name)
	return func(node *html.Node) bool {
		return (node.Type == html.ElementNode &&
			(strings.ToLower(node.Data) == name) &&
			(id == "" || getNodeAttr(node, "id") == id) &&
			(class == "" || getNodeAttr(node, "class") == class))
	}
}

func getNodeAttr(node *html.Node, key string) string {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func getNodeText(node *html.Node) string {
	if node == nil {
		return ""
	}
	textChild := node.FirstChild
	if textChild == nil || textChild.Type != html.TextNode {
		return ""
	}
	return textChild.Data
}
