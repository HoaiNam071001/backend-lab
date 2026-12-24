# Ghi chú: Tiến trình chậm ghi đè dữ liệu mới

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Worker kiểm tra xong rồi bị khựng, tỉnh dậy ghi đè bản cũ lên bản mới. Job dọn dẹp xóa đúng bản vừa được dùng lại. Hai lỗi này gặp nhau tạo ra sự cố DNS của DynamoDB tháng 10/2025.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/53-stale-writer-generation/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Worker A khựng 500 ms**

| Cách | Bản cuối (đúng là 5) | Worker B mất |
| --- | --- | --- |
| Kiểm tra trước, ghi sau | 2 | 3 ms |
| So generation trong câu ghi | 5 | 3 ms |
| FOR UPDATE từ lúc kiểm tra | 5 | 512 ms |

**Dọn dẹp trong lúc quay về bản 1**

| Cách | DNS trả lời |
| --- | --- |
| Đọc trước, xóa sau | rỗng |
| Chỉ job dọn dẹp khóa | rỗng |
| Cả hai bên khóa | 10.0.0.5 |
| Khóa ngoại | 10.0.0.1 |

## Cách chọn và vì sao

- Mọi lần ghi mang theo generation, nơi lưu từ chối số cũ.
- Quan hệ "đang dùng" thì để khóa ngoại canh.

## Đánh đổi và giới hạn

- Bản "chỉ job khóa" ban đầu được viết như một cách **đúng**, và test chứng minh nó sai: ở `READ COMMITTED`, câu `UPDATE ... FROM` chờ khóa xong vẫn dùng dòng của bảng kia từ lúc câu lệnh bắt đầu.
- Khóa ngoại chỉ dùng được trong một database.

## Tài liệu nên đọc

- https://www.infoq.com/news/2025/11/aws-dynamodb-outage-postmortem
- https://www.postgresql.org/docs/16/transaction-iso.html#XACT-READ-COMMITTED
- https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
