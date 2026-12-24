# Ghi chú: Thu hồi token ở quy mô lớn

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

JWT tự nó đủ để vào cửa, nên đăng xuất không hủy được nó. Refresh token sống lâu mà bị trộm thì kẻ trộm ở lại rất lâu, và không ai hay biết.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/45-token-revocation/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Thu hồi**: 500 người, thu hồi ở phút 61.

| Cách | Kẻ trộm còn vào được | Hỏi kho mỗi 100 request | Phải nhớ |
| --- | --- | --- | --- |
| Token 24 giờ | 239 phút (hết bài) | 0 | 0 |
| Kho phiên | 0 | 100 | 500 |
| Danh sách hủy | 0 | 100 | 1 |
| Token 5 phút + refresh | 4 phút | 20 | 500 |

Với token 15 phút: 14 phút, 6,5 lần hỏi.

**Refresh token bị trộm**: 30 ngày.

| Cách | Kẻ trộm ở lại | Chủ phải đăng nhập lại |
| --- | --- | --- |
| Dùng lại được | 30 ngày | 0 |
| Dùng một lần | 30 ngày | 1 |
| Dùng một lần + hủy cả nhóm | 8 giờ | 1 |

## Cách chọn và vì sao

- Một trang web: kho phiên, khỏi JWT.
- Nhiều dịch vụ: access token ngắn, refresh token dùng một lần, thấy dùng lại thì hủy cả nhóm.
- Thao tác nguy hiểm thì hỏi kho.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Kho phiên là map trong RAM, đếm số lần hỏi chứ không đo thời gian.
- Token được ký HMAC bằng thư viện chuẩn để học. Dự án thật nên dùng thư viện JWT đã được kiểm chứng.
- Hủy cả nhóm có thể báo động nhầm khi mạng chập chờn.

## Tài liệu nên đọc

- https://datatracker.ietf.org/doc/html/rfc9700
- https://auth0.com/docs/secure/tokens/refresh-tokens/refresh-token-rotation
- https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_for_Java_Cheat_Sheet.html

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
