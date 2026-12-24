# Ghi chú: Hot key và request coalescing

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Một key được hỏi quá nhiều chiếm hết database, làm chậm cả những key không liên quan.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/52-request-coalescing/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

Database giả lập: 10 chỗ, 20 ms mỗi query, tức 500 query/giây. Các kênh khác 100 request/giây. Chạy 1,5 giây.

**Cùng một câu hỏi**, 2.000 request/giây.

| Cách | Query cho kênh nóng | Kênh khác thành công | p99 |
| --- | --- | --- | --- |
| Mỗi request một query | 2.999 | 6% | 268 ms |
| Gộp | 72 | 100% | 21 ms |
| Gộp + cache 200 ms | 7 | 100% | 21 ms |

**Nhiều server**

| Cách | Server | Query | p99 kênh khác |
| --- | --- | --- | --- |
| Rải ngẫu nhiên | 10 | 571 | 27 ms |
| Rải ngẫu nhiên | 50 | 633 | 115 ms |
| Rải ngẫu nhiên | 100 | 683 | 220 ms |
| Theo key | 50 | 72 | 21 ms |

**Không gộp được**, 1.000 request/giây.

| Cách | Kênh khác | Kênh nóng |
| --- | --- | --- |
| Chỉ gộp | 31% | 30% |
| Giới hạn 1 | 100% | 7% |
| Giới hạn 3 | 100% | 19% |
| Giới hạn 10 | 100% (p99 31 ms) | 56% |

## Cách chọn và vì sao

- Câu hỏi trùng thì gộp, thêm cache ngắn nếu chấp nhận dữ liệu hơi cũ.
- Nhiều server thì định tuyến theo key.
- Không trùng thì giới hạn đồng thời theo key.

## Đánh đổi và giới hạn

- Lúc đầu tưởng rải ngẫu nhiên ra 20 server sẽ làm lỗi hàng loạt. Đo ra thì không: singleflight trên từng server vẫn chặn được số query cùng lúc, nên chỉ chậm chứ không lỗi. Bài đã viết lại theo số đo.
- Các server trong bài là các nhóm singleflight trong một tiến trình, không có mạng.
- Phần cơ bản của singleflight ở chủ đề 17.

## Tài liệu nên đọc

- https://discord.com/blog/how-discord-stores-trillions-of-messages
- https://pkg.go.dev/golang.org/x/sync/singleflight

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
