// Package workshop talks to the Steam Workshop so HyperHoster can discover and
// import tModLoader mods (Steam app 1281930). It uses the public, key-free
// endpoints for metadata and collections, and the keyed IPublishedFileService
// for text search. Actually downloading a mod is done through SteamCMD
// (anonymous workshop_download_item) — see pkg/steamcmd.
package workshop

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// TModLoaderAppID is the Steam app id whose Workshop hosts tModLoader mods.
const TModLoaderAppID = "1281930"

// Item is a Workshop entry (a mod or a collection).
type Item struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	FileSize    int64  `json:"fileSize"`
	PreviewURL  string `json:"previewUrl"`
	AppID       string `json:"appId"`
	Subs        int    `json:"subscriptions"`
	Updated     int64  `json:"updated"`
}

// idRe pulls a numeric id out of a Workshop/collection URL.
var idRe = regexp.MustCompile(`(?:[?&]id=|/filedetails/\?id=|/)(\d{4,})`)

// ParseID extracts a Workshop item/collection id from a raw id or a URL.
func ParseID(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if isDigits(s) {
		return s
	}
	if m := idRe.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	// last resort: the longest digit run
	best := ""
	for _, run := range regexp.MustCompile(`\d+`).FindAllString(s, -1) {
		if len(run) > len(best) {
			best = run
		}
	}
	return best
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Client calls the Steam Workshop web API.
type Client struct{ http *http.Client }

// New builds a Workshop client.
func New() *Client { return &Client{http: &http.Client{Timeout: 25 * time.Second}} }

// --- public (no key) : GetPublishedFileDetails --------------------------------

// flexInt64 decodes a JSON value that Steam returns as either a string or a
// number (file_size is a string on GetPublishedFileDetails).
type flexInt64 int64

func (f *flexInt64) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil // tolerate unexpected shapes rather than fail the whole batch
	}
	*f = flexInt64(n)
	return nil
}

type pubFileDetail struct {
	PublishedFileID string    `json:"publishedfileid"`
	Result          int       `json:"result"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	FileSize        flexInt64 `json:"file_size"`
	PreviewURL      string    `json:"preview_url"`
	ConsumerAppID   int64     `json:"consumer_app_id"`
	Subscriptions   int       `json:"subscriptions"`
	TimeUpdated     int64     `json:"time_updated"`
}

// Details fetches metadata for one or more Workshop ids. No API key required.
func (c *Client) Details(ctx context.Context, ids ...string) ([]Item, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	form := url.Values{}
	form.Set("itemcount", strconv.Itoa(len(ids)))
	for i, id := range ids {
		form.Set(fmt.Sprintf("publishedfileids[%d]", i), id)
	}

	var out struct {
		Response struct {
			PublishedFileDetails []pubFileDetail `json:"publishedfiledetails"`
		} `json:"response"`
	}
	if err := c.postForm(ctx, "https://api.steampowered.com/ISteamRemoteStorage/GetPublishedFileDetails/v1/", form, &out); err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(out.Response.PublishedFileDetails))
	for _, d := range out.Response.PublishedFileDetails {
		if d.Result != 1 {
			continue // not found / hidden
		}
		items = append(items, Item{
			ID: d.PublishedFileID, Title: d.Title, Description: d.Description,
			FileSize: int64(d.FileSize), PreviewURL: d.PreviewURL,
			AppID: strconv.FormatInt(d.ConsumerAppID, 10), Subs: d.Subscriptions, Updated: d.TimeUpdated,
		})
	}
	return items, nil
}

// --- public (no key) : GetCollectionDetails -----------------------------------

// Collection resolves a Workshop collection id to its child item ids, in order.
func (c *Client) Collection(ctx context.Context, id string) ([]string, error) {
	form := url.Values{}
	form.Set("collectioncount", "1")
	form.Set("publishedfileids[0]", id)

	var out struct {
		Response struct {
			CollectionDetails []struct {
				Result   int `json:"result"`
				Children []struct {
					PublishedFileID string `json:"publishedfileid"`
					SortOrder       int    `json:"sortorder"`
				} `json:"children"`
			} `json:"collectiondetails"`
		} `json:"response"`
	}
	if err := c.postForm(ctx, "https://api.steampowered.com/ISteamRemoteStorage/GetCollectionDetails/v1/", form, &out); err != nil {
		return nil, err
	}
	if len(out.Response.CollectionDetails) == 0 || out.Response.CollectionDetails[0].Result != 1 {
		return nil, fmt.Errorf("workshop: %s is not a collection", id)
	}
	ids := make([]string, 0)
	for _, ch := range out.Response.CollectionDetails[0].Children {
		ids = append(ids, ch.PublishedFileID)
	}
	return ids, nil
}

// --- keyed : IPublishedFileService/QueryFiles (search) ------------------------

// Search finds tModLoader mods by text. Requires a Steam Web API key
// (https://steamcommunity.com/dev/apikey).
func (c *Client) Search(ctx context.Context, apiKey, query string, count int) ([]Item, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("workshop: search needs a Steam Web API key")
	}
	if count <= 0 || count > 30 {
		count = 20
	}
	q := url.Values{}
	q.Set("key", apiKey)
	q.Set("appid", TModLoaderAppID)
	q.Set("search_text", query)
	q.Set("numperpage", strconv.Itoa(count))
	q.Set("query_type", "12") // ranked by text-search relevance
	q.Set("return_short_description", "true")
	q.Set("return_previews", "true")
	q.Set("return_metadata", "true")

	u := "https://api.steampowered.com/IPublishedFileService/QueryFiles/v1/?" + q.Encode()
	var out struct {
		Response struct {
			Total                int `json:"total"`
			PublishedFileDetails []struct {
				PublishedFileID  string    `json:"publishedfileid"`
				Title            string    `json:"title"`
				ShortDescription string    `json:"short_description"`
				FileSize         flexInt64 `json:"file_size"`
				PreviewURL       string    `json:"preview_url"`
				TimeUpdated      int64     `json:"time_updated"`
			} `json:"publishedfiledetails"`
		} `json:"response"`
	}
	if err := c.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(out.Response.PublishedFileDetails))
	for _, d := range out.Response.PublishedFileDetails {
		if d.PublishedFileID == "" {
			continue
		}
		items = append(items, Item{
			ID: d.PublishedFileID, Title: d.Title, Description: d.ShortDescription,
			FileSize: int64(d.FileSize), PreviewURL: d.PreviewURL, AppID: TModLoaderAppID, Updated: d.TimeUpdated,
		})
	}
	return items, nil
}

// --- transport ---------------------------------------------------------------

func (c *Client) postForm(ctx context.Context, endpoint string, form url.Values, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "HyperHoster/0.1")
	return c.do(req, v)
}

func (c *Client) getJSON(ctx context.Context, endpoint string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "HyperHoster/0.1")
	return c.do(req, v)
}

func (c *Client) do(req *http.Request, v any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("workshop API: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("workshop API returned %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// HumanSize renders a byte count for the UI.
func HumanSize(b int64) string {
	const u = 1024
	if b < u {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(u), 0
	for n := b / u; n >= u; n /= u {
		div *= u
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGT"[exp])
}
