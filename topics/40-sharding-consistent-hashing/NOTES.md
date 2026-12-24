# Ghi chú: Sharding và consistent hashing

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

`hash % n` thì thêm một máy phải dời gần hết dữ liệu. Chọn shard key sai thì ghi dồn một shard, hoặc mỗi lần đọc phải hỏi mọi shard.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/40-sharding-consistent-hashing/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Thêm máy**: 100.000 key, 4 lên 5 máy.

| Cách | Phải dời | Dời thừa | Máy nặng nhất |
| --- | --- | --- | --- |
| hash % n | 79,9% | 60.035 | 1,0 lần |
| Vòng, 1 điểm | 30,8% | 0 | 1,5 lần |
| Vòng, 200 điểm | 20,5% | 0 | 1,05 lần |
| Rendezvous | 20,0% | 0 | 1,0 lần |

9 lên 10 máy: `hash % n` dời 90%, vòng 200 điểm dời 9%.

**Shard key**: 8 shard, 1.000 shop, shop lớn chiếm 30%.

| Shard key | Shard nóng nhất | Shard mỗi lần đọc |
| --- | --- | --- |
| Ngày tạo | 100% | 8 |
| Shop | 38,8% | 1 |
| Mã đơn | 12,6% | 8 |
| Shop, shop lớn chia 2 | 24,3% | 1,3 |
| Shop, shop lớn chia 4 | 16,8% | 1,9 |
| Shop, shop lớn chia 8 | 13,0% | 3,1 |

## Cách chọn và vì sao

- Ít máy: rendezvous. Nhiều máy: vòng có virtual node. Database: số ô cố định.
- Shard theo khách hàng, chia nhỏ riêng khách quá lớn.
- Shard là việc làm sau cùng.

## Đánh đổi và giới hạn

- Chỉ tính vị trí key, không dời dữ liệu thật.
- "Mỗi lần ghi kéo theo một lần đọc" là giả định của bài.
- Danh sách khách lớn phải được lưu ở đâu đó, và khách nhỏ lớn lên thì phải chuyển.

## Tài liệu nên đọc

- https://en.wikipedia.org/wiki/Consistent_hashing
- https://en.wikipedia.org/wiki/Rendezvous_hashing
- https://redis.io/docs/latest/operate/oss_and_stack/reference/cluster-spec/
- https://www.figma.com/blog/how-figmas-databases-team-lived-to-tell-the-scale/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
