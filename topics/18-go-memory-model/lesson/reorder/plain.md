```go
x = 1
r1 = y
```

👉 Bấm **Chạy**, rồi bấm thêm vài lần. Trên máy đo mẫu, trong 1 triệu lượt có khoảng **17.000 đến 110.000 lượt** cả hai cùng thấy 0. Mỗi lần chạy ra một con số khác.

Kể cả khi máy bạn ra 0, code vẫn sai. Nhiều thứ quyết định con số này: loại CPU, số nhân, phiên bản trình biên dịch, máy đang bận hay rảnh. Chip ARM (Mac M, nhiều máy cloud) còn được phép đảo thứ tự **nhiều hơn** Intel.

Đây là lý do câu *"tôi chạy thử cả nghìn lần rồi, không sao"* không chứng minh được gì. Công cụ tìm đúng loại lỗi này là:

```
RACE_DEMO=1 go test -race -run RaceDetector ./topics/18-go-memory-model/
```

Race detector không chờ lỗi xảy ra. Nó báo ngay khi thấy hai goroutine đụng cùng một biến mà **không có gì đồng bộ** ở giữa.
