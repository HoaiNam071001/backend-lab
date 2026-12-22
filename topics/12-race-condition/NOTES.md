# Ghi chú: Race condition

## Vấn đề

Nhiều goroutine cùng đọc và ghi một biến mà không đồng bộ. `c++` thực ra là ba bước: đọc, cộng, ghi.
Hai goroutine cùng đọc 5 thì cả hai cùng ghi 6, mất một lần tăng.

Ở production: đếm sai lượt dùng, vượt quota, bán quá số lượng tồn. Không crash, không log lỗi,
thường chỉ lộ ra khi tải cao.

## Tái hiện

100 goroutine × 1.000 lần, mong đợi 100.000. Đo trên Apple M1 Pro (8 nhân), Go 1.27.2.

| Bản naive | Kết quả thực tế (5 lần chạy) |
|---|---|
| Không mở rộng cửa sổ race | 11.894 – 37.331 |
| Có `runtime.Gosched()` giữa đọc và ghi | 991 – 1.055 |

`Gosched` không tạo ra lỗi mới, chỉ làm lỗi có sẵn lộ rõ hơn.

Race detector chỉ ra đúng dòng ghi trong `experiment.go`:

```bash
RACE_DEMO=1 go test -race -run RaceDetector ./topics/12-race-condition/   # cố ý FAIL
```

## Các cách đã thử

ns cho mỗi lần tăng (càng thấp càng tốt), trung vị 3 lần chạy:

| Cách | 1 goroutine | 8 | 100 | 1000 |
|---|---|---|---|---|
| `atomic.Int64.Add` | 8,7 | 28 | 67 | 69 |
| `sync.Mutex` | 16 | 106 | 123 | 122 |
| CAS | 11 | 128 | 184 | 330 |
| Channel (một goroutine sở hữu) | 36 | 70 | 187 | 563 |

```bash
go test -run '^$' -bench . -benchmem -count 3 ./topics/12-race-condition/
```

| Cách | Ưu | Nhược |
|---|---|---|
| atomic | Nhanh nhất ở mọi mức trong phép đo này | Chỉ bảo vệ một giá trị |
| mutex | Bảo vệ được cả một đoạn logic, nhiều biến; chi phí gần như đứng yên từ 8 đến 1000 goroutine | Chậm hơn atomic khoảng 2–4 lần; quên unlock hoặc khóa sai thứ tự sẽ treo |
| CAS | Không giữ khóa, hợp khi ít tranh chấp | Tranh chấp cao thì làm lại liên tục |
| Channel | Trạng thái có đúng một chủ, dễ ghép với `select`, hủy, gom lô | Đắt nhất cho việc chỉ đếm khi nhiều goroutine |

CAS khi mở rộng cửa sổ race: khoảng 6,5 triệu lần thử lại cho 100.000 lần tăng thành công
(không mở rộng: khoảng 212 nghìn). Đây là cái giá của cách làm lạc quan khi tranh chấp cao.

## Cách chọn và vì sao

- Chỉ đếm hoặc bật/tắt một cờ: `atomic`.
- Có từ hai biến phải khớp nhau, hoặc "kiểm tra rồi mới làm" (còn hàng thì trừ): `mutex`.
  Hai lệnh atomic liền nhau không còn là một thao tác nguyên tử.
- Channel: khi cần chuyển quyền sở hữu dữ liệu hoặc điều phối luồng xử lý, không phải để đếm.

## Đánh đổi và khi nào không dùng

- Mọi cách ở đây chỉ đúng **trong một process**. Chạy nhiều instance thì phải để DB hoặc Redis đảm bảo
  (`UPDATE ... SET c = c + 1`, khóa dòng, version). Xem chủ đề 13 và 27.
- `-race` chỉ bắt data race trên những đoạn code thực sự chạy. Nó không bắt race về logic: khóa để đọc,
  mở khóa, rồi khóa lại để ghi thì hết data race nhưng vẫn mất cập nhật.
  Sự cố AWS DynamoDB 2025 (xem CASE_STUDIES.md) là kiểu "bản cũ ghi đè bản mới", chủ đề 53.
- Benchmark này có đoạn găng cực ngắn. Đoạn găng dài hơn thì thứ hạng có thể khác, nên đo lại.

## Tài liệu nên đọc

- https://go.dev/doc/articles/race_detector
- https://go.dev/ref/mem
