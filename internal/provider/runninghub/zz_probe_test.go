package runninghub

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/trae/runninghub2api/internal/store"
)

func TestProbeTeamId2(t *testing.T) {
	st, err := store.Open("../../../data")
	if err != nil { t.Skip(err) }
	a, err := st.GetAccount(2)
	if err != nil { t.Skip(err) }
	hc := &http.Client{Timeout: 20 * time.Second}
	call := func(method, path string, body any) string {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, "https://www.runninghub.cn"+path, rd)
		req.Header.Set("Authorization", "Bearer "+a.AccessToken)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/plain, */*")
		req.Header.Set("client", "WEB")
		resp, err := hc.Do(req)
		if err != nil { return "ERR " + err.Error() }
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		s := string(raw)
		if len(s) > 260 { s = s[:260] + "..." }
		return fmt.Sprintf("http=%d %s", resp.StatusCode, s)
	}
	for _, p := range []string{"/uc/user/me", "/uc/user/detail", "/uc/user/profile", "/uc/user/get", "/uc/me", "/uc/user/info/detail"} {
		fmt.Printf("%-24s %s\n", "GET "+p, call("GET", p, nil))
	}
	for _, p := range []string{"/uc/team/joined", "/uc/team/relation/list", "/uc/team/list/all", "/uc/team/mine/list"} {
		fmt.Printf("%-24s %s\n", "POST "+p, call("POST", p, map[string]any{}))
	}
	_ = strings.TrimSpace
}
