# Ghi chú: Rollout cấu hình an toàn

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

File cấu hình tới mọi server trong vài giây. File hỏng làm sập tất cả, file hợp lệ nhưng sai thì không kiểm tra nào bắt được.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/51-safe-config-rollout/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

Mô phỏng thời gian ảo, 60 phút.

**File hỏng 30 phút**, 50 server, 20 server khởi động lại.

| Cách | Phục vụ được |
| --- | --- |
| Panic | 50% |
| Giữ bản cũ trong RAM | 83,3% |
| Giữ bản cũ trên đĩa | 100% |

Chỉ 1 server khởi động lại: bản trong RAM được 99,2%. Cả 50: bản trên đĩa vẫn 100%.

**Luật chặn nhầm 30%**, 200 server, người trực mất 20 phút.

| Cách | Request bị chặn nhầm | Server dính |
| --- | --- | --- |
| Phát hết một lúc | 239.786 (10%) | 200 |
| Chia đợt, không xem | 211.039 (8,8%) | 200 |
| Canary | 559 (0,02%) | 2 |

Phát hết một lúc, người trực chỉ mất 5 phút: 59.658.

## Cách chọn và vì sao

- Kiểm tra trước khi nhận, giữ bản tốt cuối cùng trên đĩa, và báo động.
- Phát từng đợt, so với nhóm đối chứng, tự lùi.
- Chọn trước fail-open hay fail-closed cho từng tính năng.

## Đánh đổi và giới hạn

- Là mô phỏng: không có mạng, không có retry của client.
- Canary làm cấu hình tốt tới nơi chậm hơn 20 phút.
- Lỗi nhẹ hơn ngưỡng 1 điểm phần trăm thì canary không thấy.

## Tài liệu nên đọc

- https://blog.cloudflare.com/18-november-2025-outage/
- https://sre.google/workbook/canarying-releases/
- https://sre.google/workbook/configuration-design/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
