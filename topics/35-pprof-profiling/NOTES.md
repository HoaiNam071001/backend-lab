# Ghi chú: Profiling với pprof

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Sửa theo linh cảm thì thường sửa nhầm chỗ. CPU profile chỉ ra chỗ tốn CPU, còn khi CPU rảnh mà vẫn chậm thì phải xem mutex profile.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/35-pprof-profiling/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**CPU profile** (chạy 1 giây)

| Cách | Dòng/giây | So với ban đầu |
| --- | --- | --- |
| Ban đầu | 283.968 | 1,0 |
| Sửa Sprintf (đoán) | 298.523 | 1,3 (các lần chạy: 0,8 đến 1,3) |
| Sửa regexp.Compile (theo profile) | 1.346.105 | 5,6 (các lần chạy: 4,2 đến 5,6) |

Trong bản ban đầu: `regexp.Compile` 35% CPU, GC chạy nền 14%, `Sprintf` 6 đến 8%.

**Mutex** (nạp một key mất 5 ms)

| Cách | Request/giây | Tổng thời gian chờ khóa | CPU dùng |
| --- | --- | --- | --- |
| Khóa rộng, 16 worker | 187 | 15,6 giây | 0,04 nhân |
| Khóa rộng, 64 worker | 166 | 74,1 giây | 0,04 nhân |
| Khóa hẹp, 16 worker | 2.499 | gần 0 | 0,05 nhân |
| Khóa hẹp, 64 worker | 11.792 | gần 0 | 0,1 nhân |

## Cách chọn và vì sao

- Đo trước, sửa sau. Hàm chiếm 8% thì sửa hết cỡ cũng chỉ nhanh hơn 1,09 lần.
- Không gọi mạng hay DB khi đang giữ mutex.

## Đánh đổi và giới hạn

- `profile.go` tự đọc file profile để in lên giao diện. Dự án thật dùng `go tool pprof`.
- Test so tốc độ (`speed_test.go`) không chạy với `-race`, nên CI không chạy nó. Muốn chạy thì dùng `go test` thường.
- CPU profile lấy mẫu 100 lần/giây, nên phần trăm lệch vài điểm giữa các lần chạy.
- Mỗi tiến trình chỉ chạy được một CPU profile một lúc: bấm Chạy hai variant cùng lúc thì một cái báo lỗi.

## Tài liệu nên đọc

- https://go.dev/blog/pprof
- https://go.dev/doc/diagnostics
- https://pkg.go.dev/net/http/pprof

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
