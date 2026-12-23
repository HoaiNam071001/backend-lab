package goroutineleak

import (
	"context"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestAbandonedSend(t *testing.T) {
	labtest.CheckAll(t, "15", "abandoned-send", labtest.Params{"requests": 100, "timeout_ms": 5, "service_ms": 30})
}

func TestForgottenWorker(t *testing.T) {
	labtest.CheckAll(t, "15", "forgotten-worker", labtest.Params{"batches": 20, "workers": 3, "items": 10})
}

// Cách dùng goleak trong dự án thật: một dòng defer ở đầu test. Test đỏ nếu còn goroutine lạ.
func TestSolutionsWithGoleak(t *testing.T) {
	for _, v := range []string{"buffered", "ctx"} {
		t.Run(v, func(t *testing.T) {
			defer goleak.VerifyNone(t)
			handle(context.Background(), v, 5*time.Millisecond, 20*time.Millisecond, nil)
		})
	}
}

// goleak phải bắt được bản naive. Dùng goleak.Find để nhận lỗi thay vì làm test đỏ.
func TestGoleakCatchesNaive(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	opt := goleak.IgnoreCurrent()
	// Dịch vụ chậm hơn timeout rất nhiều, để máy bận cũng không làm kết quả về kịp.
	if handle(context.Background(), "unbuffered", time.Millisecond, 300*time.Millisecond, release) {
		t.Fatal("handler phải hết timeout trước khi dịch vụ trả lời")
	}
	time.Sleep(400 * time.Millisecond) // qua lúc dịch vụ trả lời, goroutine đã kẹt ở lệnh gửi
	err := goleak.Find(opt)
	if err == nil {
		t.Fatal("goleak không thấy goroutine bị kẹt")
	}
	t.Logf("goleak báo:\n%v", err)
}
