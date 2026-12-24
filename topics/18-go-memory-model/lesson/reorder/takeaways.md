### Happens-before: những gì được đảm bảo

"A happens-before B" nghĩa là B chắc chắn thấy kết quả của A. Go đảm bảo điều đó ở các chỗ sau:

| A | B |
|---|---|
| Trước lệnh `go f()` | Bên trong `f` |
| Gửi vào channel | Nhận được từ channel đó |
| `close(ch)` | Nhận được tín hiệu đóng |
| `mu.Unlock()` | `mu.Lock()` tiếp theo |
| `wg.Done()` | `wg.Wait()` trả về |
| `atomic.Store` | `atomic.Load` đọc được giá trị đó |

**Không** có trong bảng: `time.Sleep`, "chắc là nó chạy xong rồi", và việc một goroutine kết thúc mà không báo ai.

### Cần nhớ

- Hai goroutine cùng đụng một biến, ít nhất một bên ghi, không có gì trong bảng trên ở giữa: đó là data race.
- Không có "data race vô hại". Tài liệu của Go viết rõ: chương trình có data race thì đừng cố suy luận nó sẽ ra sao.
- Chạy `go test -race` trong CI.

### Câu hỏi phỏng vấn hay gặp

- Vì sao phải khóa cả khi chỉ đọc?
- Dùng `time.Sleep` để chờ goroutine khác ghi xong, sai ở đâu?
- Race detector báo sạch thì có chắc chắn không còn data race? (Không, nó chỉ thấy những đoạn code đã thật sự chạy.)
