### Chọn cách nào

| Tình huống | Dùng |
|---|---|
| Viết được bằng một câu SQL | `UPDATE ... WHERE điều_kiện` |
| Hay đụng nhau, xử lý ngắn | `FOR UPDATE` |
| Hiếm đụng nhau, hoặc xử lý lâu, hoặc có người dùng ngồi giữa | Cột `version` |
| Bất biến trải trên nhiều dòng | `SERIALIZABLE` kèm retry (chủ đề 05) |

### Cần nhớ

- Luôn kiểm tra `RowsAffected()`.
- Dùng cột `version` kiểu số, đừng dùng `updated_at`: hai lần ghi có thể trùng thời gian.
- Quá nhiều người tranh **một** dòng (vé concert, flash sale) thì không cách nào ở đây đủ nhanh. Phải chia nhỏ dòng đó ra (chủ đề 08).

### Câu hỏi phỏng vấn hay gặp

- Lock bi quan và lạc quan khác nhau thế nào? Khi nào chọn cái nào?
- Hai người mua món cuối cùng cùng lúc, bạn chống bán khống ra sao?
- Optimistic lock có thật sự là "khóa" không?
