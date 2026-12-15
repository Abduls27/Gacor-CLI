package cache

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

const releasesAPI = "https://api.github.com/repos/redis-windows/redis-windows/releases"

var httpClient = &http.Client{Timeout: 30 * time.Second}

type Release struct {
	Version string
	URL     string
}

type ghRelease struct {
	TagName string `json:"tag_name"`
	Draft   bool   `json:"draft"`
	Prerelease bool `json:"prerelease"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// FetchAvailableVersions mengambil release stabil dari GitHub redis-windows
// dan memilih asset zip x64 untuk tiap versi.
// FetchAvailableVersions mengembalikan hanya patch terbaru untuk tiap series (major.minor).
func FetchAvailableVersions() ([]Release, error) {
	var raw []ghRelease
	if err := fetchJSON(releasesAPI, &raw); err != nil {
		return nil, fmt.Errorf("failed to fetch Redis releases: %w", err)
	}

	var all []Release
	for _, r := range raw {
		if r.Draft || r.Prerelease {
			continue
		}
		version := strings.TrimPrefix(r.TagName, "v")
		url := pickAsset(r.Assets)
		if version == "" || url == "" {
			continue
		}
		all = append(all, Release{Version: version, URL: url})
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("no Redis Windows x64 release with a zip asset was found")
	}
	return latestPerSeries(all), nil
}

// latestPerSeries mengambil versi tertinggi untuk tiap major.minor.
func latestPerSeries(releases []Release) []Release {
	latest := make(map[string]Release)
	for _, r := range releases {
		parts := strings.Split(r.Version, ".")
		if len(parts) < 2 {
			continue
		}
		series := parts[0] + "." + parts[1]
		if cur, ok := latest[series]; !ok || compareVersion(r.Version, cur.Version) > 0 {
			latest[series] = r
		}
	}
	result := make([]Release, 0, len(latest))
	for _, r := range latest {
		result = append(result, r)
	}
	sort.Slice(result, func(i, j int) bool {
		return compareVersion(result[i].Version, result[j].Version) > 0
	})
	return result
}

func pickAsset(assets []struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}) string {
	for _, a := range assets {
		name := strings.ToLower(a.Name)
		if strings.HasSuffix(name, ".zip") && strings.Contains(name, "x64") {
			return a.BrowserDownloadURL
		}
	}
	return ""
}

func fetchJSON(source string, target any) error {
	req, err := http.NewRequest(http.MethodGet, source, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "gacor cache manager")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("server returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("invalid JSON metadata: %w", err)
	}
	return nil
}

func compareVersion(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var na, nb int
		if i < len(pa) {
			na, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			nb, _ = strconv.Atoi(pb[i])
		}
		if na != nb {
			if na > nb {
				return 1
			}
			return -1
		}
	}
	return 0
}