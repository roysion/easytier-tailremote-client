// Package update 检查 GitHub Releases 是否有新版本。
package update

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const latestURL = "https://api.github.com/repos/roysion/easytier-tailremote-client/releases/latest"

// Release 是 GitHub Release 的简要信息。
type Release struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

// Check 查询最新版本，并判断是否比 current 新。
func Check(current string) (*Release, bool, error) {
	client := &http.Client{Timeout: 6 * time.Second}
	req, err := http.NewRequest(http.MethodGet, latestURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", "easytier-tailremote-client")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("GitHub API 返回 HTTP %d", resp.StatusCode)
	}
	var rel Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, false, err
	}
	if rel.TagName == "" {
		return nil, false, fmt.Errorf("未获取到版本号")
	}
	return &rel, IsNewer(current, rel.TagName), nil
}

// IsNewer 判断 latest 是否比 current 新（支持 v 前缀和 -dev 后缀）。
func IsNewer(current, latest string) bool {
	cur := strings.TrimPrefix(strings.TrimSpace(current), "v")
	lat := strings.TrimPrefix(strings.TrimSpace(latest), "v")
	if lat == "" || lat == cur {
		return false
	}
	c, l := parse(cur), parse(lat)
	for i := 0; i < 3; i++ {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	// 数字版本相同：正式版比 -dev 新
	return strings.Contains(cur, "-") && !strings.Contains(lat, "-")
}

func parse(s string) [3]int {
	var v [3]int
	base := strings.SplitN(s, "-", 2)[0]
	parts := strings.Split(base, ".")
	for i := 0; i < 3 && i < len(parts); i++ {
		v[i], _ = strconv.Atoi(parts[i])
	}
	return v
}
