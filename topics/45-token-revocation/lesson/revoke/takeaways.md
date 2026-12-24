### Cần nhớ

- JWT không hủy được, trừ khi có chỗ để ghi là nó đã bị hủy.
- Chọn theo câu hỏi: **chậm bao lâu thì chấp nhận được?**

| Tình huống | Chọn |
|---|---|
| Một trang web, một database | Kho phiên |
| Nhiều dịch vụ, nhiều request | Token ngắn + refresh |
| Có vài thao tác nguy hiểm (chuyển tiền) | Token ngắn, riêng thao tác đó thì hỏi kho |

### Hủy tất cả token của một người

Ghi vào hồ sơ người dùng `tokens_valid_after = now()`. Token nào cấp trước mốc đó thì từ chối. Một dòng, thay vì tìm từng token.

### Kho chết thì sao?

Giống rate limiter: chọn trước là **cho vào** hay **chặn**. Với quyền truy cập thì thường là chặn.

### Câu hỏi phỏng vấn hay gặp

- Làm sao đăng xuất khi dùng JWT?
- JWT và session, chọn cái nào? Vì sao?
