# Ghi chú: Tiến hóa API

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

App cũ nằm trên máy người dùng, không deploy lại được. Bỏ hay đổi tên một trường thì app cũ hỏng, nhiều khi hỏng im lặng. Thêm trường thì an toàn khi đọc, nhưng có thể mất khi app cũ ghi lại.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/42-api-evolution/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

Server HTTP thật trong tiến trình, 200 người dùng, 120 còn app cũ.

**Đổi câu trả lời**

| Cách | App cũ đúng | Hiện sai im lặng | App báo lỗi |
| --- | --- | --- | --- |
| Đổi tên trường | 0 | 120 | 0 |
| Đổi kiểu | 0 | 0 | 120 |
| Thêm trường | 120 | 0 | 0 |
| Khai báo phiên bản | 120 | 0 | 0 |

**Đọc rồi ghi lại**

| Cách | Mất trường mới |
| --- | --- |
| PUT thay cả bản ghi | 120 |
| Không gửi thì giữ | 0 |
| PATCH | 0 |

## Cách chọn và vì sao

- Chỉ thêm, không bớt, không đổi nghĩa.
- Thay đổi lớn thì dùng phiên bản. Không khai báo thì coi là bản cũ nhất.
- Cập nhật một phần thì dùng `PATCH`.

## Đánh đổi và giới hạn

- Trường cũ phải giữ tới khi đo thấy không còn ai dùng.
- Phân trang ổn định (một phần của mục tiêu chủ đề này) đã có ở chủ đề 04, không làm lại ở đây.

## Tài liệu nên đọc

- https://stripe.com/blog/api-versioning
- https://google.aip.dev/180
- https://www.rfc-editor.org/rfc/rfc7396

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
