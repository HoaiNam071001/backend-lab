# Ghi chú: Kafka: thứ tự và partition

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Kafka chỉ giữ thứ tự trong một partition, và mỗi partition chỉ giao cho một consumer trong nhóm. Cả hai điều đều dễ quên: cái đầu làm sai trạng thái, cái sau làm thêm máy mà không nhanh hơn.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/29-kafka-ordering-partitioning/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Thứ tự**: 1.000 đơn, mỗi đơn 5 sự kiện, 6 partition.

| Cách | Đơn sai trạng thái |
| --- | --- |
| Không key | 233 |
| Có key, mỗi message một goroutine | 47 |
| Có key, lần lượt | 0 |

**Lag**: 1.000 message mỗi giây, trong một phút.

| Cách | Sức xử lý | Tồn lại |
| --- | --- | --- |
| 3 partition, 3 consumer | 600/giây | 24.000 |
| 3 partition, 10 consumer | 600/giây | 24.000 |
| 12 partition, 10 consumer | 2.000/giây | 0 |
| 3 partition, theo lô 100 | 12.000/giây | 0 |

## Cách chọn và vì sao

- Key là thứ cần đúng thứ tự, thường là mã đơn.
- Xử lý theo lô trước, rồi mới tính tới thêm partition.
- Chọn dư partition từ đầu.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Chưa chạy với Kafka thật.
- Mức nhanh hơn của bản theo lô dựa trên giả định 5 ms cho một chuyến và 0,2 ms cho mỗi message.
- Không mô phỏng rebalance.

## Tài liệu nên đọc

- https://kafka.apache.org/documentation/#intro_concepts_and_terms
- https://docs.confluent.io/kafka/design/consumer-design.html
- https://www.confluent.io/blog/how-choose-number-topics-partitions-kafka-cluster/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
