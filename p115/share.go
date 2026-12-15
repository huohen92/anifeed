package p115

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/deadblue/elevengo/lowlevel/api"
)

// Parse115ShareLink parses a 115 share URL into share code and receive code.
func Parse115ShareLink(raw string) (shareCode, receiveCode string, ok bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" {
		return "", "", false
	}
	host := strings.ToLower(u.Hostname())
	allowed := host == "115.com" || host == "115cdn.com" || host == "anxia.com" ||
		strings.HasSuffix(host, ".115.com") || strings.HasSuffix(host, ".115cdn.com") || strings.HasSuffix(host, ".anxia.com")
	if !allowed {
		return "", "", false
	}
	path := strings.Trim(strings.TrimSpace(u.Path), "/")
	if !strings.HasPrefix(strings.ToLower(path), "s/") {
		return "", "", false
	}
	code := strings.TrimSpace(strings.TrimPrefix(path, "s/"))
	if idx := strings.Index(code, "/"); idx >= 0 {
		code = code[:idx]
	}
	if code == "" {
		return "", "", false
	}
	q := u.Query()
	receiveCode = strings.TrimSpace(q.Get("password"))
	if receiveCode == "" {
		receiveCode = strings.TrimSpace(q.Get("pwd"))
	}
	return code, receiveCode, true
}

// ReceiveShare saves the files of a 115 share link into targetCid.
type shareSnapRaw struct {
	State bool   `json:"state"`
	Error string `json:"error"`
	ErrNo int    `json:"errno"`
	Data  struct {
		UserInfo struct {
			UserID json.RawMessage `json:"user_id"`
		} `json:"userinfo"`
		ShareInfo struct {
			ShareTitle string `json:"share_title"`
		} `json:"shareinfo"`
		Count int `json:"count"`
		List  []struct {
			FID  json.RawMessage `json:"fid"`
			CID  json.RawMessage `json:"cid"`
			Name string          `json:"n"`
			FC   int             `json:"fc"`
		} `json:"list"`
	} `json:"data"`
}

func rawJSONString(raw json.RawMessage) string {
	value := strings.TrimSpace(string(raw))
	if value == "" || value == "null" {
		return ""
	}
	if strings.HasPrefix(value, `"`) {
		var out string
		if json.Unmarshal(raw, &out) == nil {
			return strings.TrimSpace(out)
		}
	}
	return strings.Trim(value, `"`)
}

func parse115ShareSnap(raw []byte) (userID string, fileIDs []string, title string, err error) {
	var snap shareSnapRaw
	if err := json.Unmarshal(raw, &snap); err != nil {
		return "", nil, "", fmt.Errorf("解析 115 分享响应失败: %w", err)
	}
	if !snap.State {
		message := strings.TrimSpace(snap.Error)
		if message == "" {
			message = fmt.Sprintf("errcode %d", snap.ErrNo)
		}
		return "", nil, "", fmt.Errorf("115 分享不可用: %s", message)
	}
	userID = rawJSONString(snap.Data.UserInfo.UserID)
	if userID == "" {
		return "", nil, "", fmt.Errorf("115 分享缺少用户 ID")
	}
	seen := map[string]bool{}
	for _, file := range snap.Data.List {
		id := rawJSONString(file.FID)
		if file.FC == 0 || id == "" {
			id = rawJSONString(file.CID)
		}
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		fileIDs = append(fileIDs, id)
	}
	if len(fileIDs) == 0 {
		return "", nil, "", fmt.Errorf("115 分享中没有可保存的文件")
	}
	return userID, fileIDs, strings.TrimSpace(snap.Data.ShareInfo.ShareTitle), nil
}

func (ag *Agent) ReceiveShare(link, targetCid string) (int, error) {
	if ag == nil || ag.Agent == nil {
		return 0, fmt.Errorf("115 客户端未登录")
	}
	shareCode, receiveCode, ok := Parse115ShareLink(link)
	if !ok {
		return 0, fmt.Errorf("不是有效的 115 分享链接")
	}
	if strings.TrimSpace(targetCid) == "" {
		return 0, fmt.Errorf("机器人转存文件夹未设置")
	}
	llc := ag.Agent.LowlevelClient()
	query := url.Values{}
	query.Set("share_code", shareCode)
	query.Set("receive_code", receiveCode)
	query.Set("cid", "0")
	query.Set("offset", "0")
	query.Set("limit", "100")
	body, err := llc.Get("https://webapi.115.com/share/snap?"+query.Encode(), map[string]string{"Accept": "application/json"}, context.Background())
	if err != nil {
		return 0, fmt.Errorf("读取 115 分享信息失败: %w", err)
	}
	raw, readErr := io.ReadAll(io.LimitReader(body, 512*1024))
	_ = body.Close()
	if readErr != nil {
		return 0, fmt.Errorf("读取 115 分享响应失败: %w", readErr)
	}
	userID, fileIDs, _, err := parse115ShareSnap(raw)
	if err != nil {
		return 0, err
	}
	receive := (&api.ShareReceiveSpec{}).Init(userID, shareCode, receiveCode, fileIDs, strings.TrimSpace(targetCid))
	if err := llc.CallApi(receive, context.Background()); err != nil {
		return 0, fmt.Errorf("转存 115 分享失败: %w", err)
	}
	return len(fileIDs), nil
}
