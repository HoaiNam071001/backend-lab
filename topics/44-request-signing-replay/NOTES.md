# Ghi chú: Chữ ký request và chống replay

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

API key chứng minh được ai gửi, không chứng minh được nội dung chưa bị sửa. Có chữ ký rồi thì vẫn bị gửi lại nguyên xi. Nhận webhook thì hay từ chối oan vì ký trên JSON đã mã hóa lại.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/44-request-signing-replay/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**5 kiểu sửa request**: API key lọt 5, chỉ ký body lọt 3, ký đủ lọt 0.

**Gửi lại**: 1 bản thật, 20 bản gửi lại ngay, 1 bản sau hơn một giờ.

| Cách | Lọt ngay | Lọt sau 1 giờ |
| --- | --- | --- |
| Chỉ chữ ký | 20 | 1 |
| + timestamp | 20 | 0 |
| + nonce | 0 | 0 |

**Webhook thật bị từ chối oan**: parse rồi mã hóa lại 4/5, dùng byte gốc 0/5.

## Cách chọn và vì sao

- Ký method, đường dẫn, query, body, timestamp và nonce, mỗi phần có độ dài đứng trước.
- So chữ ký bằng `hmac.Equal`.
- Webhook: đọc byte gốc, kiểm tra, rồi mới parse.

## Đánh đổi và giới hạn

- Nonce phải nằm ở kho dùng chung khi có nhiều instance.
- Bài dùng đồng hồ giả, và không đo tấn công theo thời gian so sánh.

## Tài liệu nên đọc

- https://pkg.go.dev/crypto/hmac
- https://docs.stripe.com/webhooks/signature
- https://www.rfc-editor.org/rfc/rfc2104

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
