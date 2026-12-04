package douyinLive

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLivePageBrotliFetch 真机验证：向 live.douyin.com 拉一次直播页，
// 确认 brotli 传输 + 解压后 parseLivePageState 仍能解析出身份与状态。
// 只在设置了 A_BR_LIVE=<live_id> 时运行，避免拖慢常规单测。
func TestLivePageBrotliFetch(t *testing.T) {
	liveID := os.Getenv("A_BR_LIVE")
	if liveID == "" {
		t.Skip("set A_BR_LIVE=<live_id> to run")
	}
	dl, ctorErr := NewDouyinLive(liveID, nil, "")
	if ctorErr != nil {
		t.Fatalf("ctor: %v", ctorErr)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	started := time.Now()
	err := dl.fetchLivePageStateWithContext(ctx)
	elapsed := time.Since(started)

	info := dl.roomInfoSnapshot()
	t.Logf("live_id=%s elapsed=%s err=%v", liveID, elapsed.Round(time.Millisecond), err)
	t.Logf("room_id=%s user_unique_id=%s live=%v known=%v",
		info.roomID, info.pushID, dl.IsKnownLiveStatus(), dl.liveStatusKnown)
	if err != nil {
		t.Fatalf("page fetch failed: %v", err)
	}
	if info.roomID == "" && info.pushID == "" {
		t.Fatalf("page parsed but no identity")
	}
}


// TestLivePageRawSize 量一下 br 传输体积，确认走的是压缩通道。
func TestLivePageRawSize(t *testing.T) {
	liveID := os.Getenv("A_BR_LIVE")
	if liveID == "" {
		t.Skip("set A_BR_LIVE=<live_id> to run")
	}
	dl, err := NewDouyinLive(liveID, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	resp, err := dl.client.R().SetHeaders(map[string]string{
		"Accept":          "text/html",
		"Accept-Encoding": "br",
		"User-Agent":      dl.userAgent,
		"Referer":         "https://live.douyin.com/",
	}).Get("https://live.douyin.com/" + liveID)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := responseBytes(resp)
	t.Logf("status=%d content_encoding=%q raw_len=%d", resp.GetStatusCode(), resp.GetHeader("Content-Encoding"), len(raw))
}
