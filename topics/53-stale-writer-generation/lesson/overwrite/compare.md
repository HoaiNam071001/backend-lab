Worker A khựng 500 ms:

| Cách | Bản cuối cùng | Worker B mất |
|---|---|---|
| Kiểm tra trước, ghi sau | **2** (sai) | 3 ms |
| So generation trong câu ghi | 5 | 3 ms |
| Khóa từ lúc kiểm tra | 5 | 512 ms |

Tăng thời gian khựng lên 3.000 ms: chỉ có cách khóa là chậm theo.
