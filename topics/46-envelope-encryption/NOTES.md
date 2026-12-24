# Ghi chú: Envelope encryption

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Mã hóa thẳng bằng khóa chính thì đổi khóa phải mã hóa lại cả kho. Mã hóa mà không gắn ngữ cảnh thì bị tráo bản mã. Dùng lại nonce thì lộ nội dung mà không cần khóa.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/46-envelope-encryption/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Xoay khóa**: 2.000 tài liệu × 64 KB, 20 khách hàng.

| Cách | Phải mã hóa lại | Thời gian | Lộ một khóa dữ liệu thì mất |
| --- | --- | --- | --- |
| Khóa chính trực tiếp | 125 MB | 116 ms | 2.000 tài liệu |
| Mỗi tài liệu một khóa | 62,5 KB | 2,2 ms | 1 tài liệu |
| Mỗi khách một khóa | 0,6 KB | dưới 0,1 ms | 100 tài liệu |

4.000 tài liệu: khóa trực tiếp mất 250 ms, mỗi tài liệu một khóa mất 3,2 ms.

**Tráo bản mã**: không AAD thì kẻ xấu có 9 tỷ. Có AAD thì giải mã báo lỗi.

**Nonce cố định**: lộ 100% nội dung chỉ bằng XOR. Nonce ngẫu nhiên: 2,1% ký tự trùng do tình cờ.

## Cách chọn và vì sao

- Data key theo khách hàng hoặc theo tài liệu, khóa chính nằm trong KMS.
- Luôn truyền AAD: bảng, cột, id dòng.
- Nonce ngẫu nhiên từ `crypto/rand`, hoặc để thư viện lo.

## Đánh đổi và giới hạn

- KMS trong bài là giả lập trong RAM. Thật thì mỗi lần gọi là một chuyến mạng.
- Code để học. Dự án thật nên dùng KMS và thư viện như Tink.
- Không chống được người chiếm được server ứng dụng.

## Tài liệu nên đọc

- https://docs.aws.amazon.com/kms/latest/developerguide/kms-cryptography.html
- https://cloud.google.com/kms/docs/envelope-encryption
- https://pkg.go.dev/crypto/cipher#NewGCMWithRandomNonce
- https://developers.google.com/tink

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
