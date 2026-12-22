| Tình huống | Dùng |
|---|---|
| Ghi thường xuyên, hoặc đoạn đọc rất ngắn | `sync.Mutex`: đơn giản, thường không thua RWMutex |
| Đọc nhiều, đoạn đọc dài, ghi ít | `sync.RWMutex` |
| Đọc cực nhiều, ghi hiếm, dữ liệu nhỏ đến vừa | `atomic.Pointer` copy-on-write |

- RWMutex có cái bẫy khác: nếu đang có người chờ `Lock`, các `RLock` mới cũng bị chặn. Gọi `RLock` lồng nhau trong cùng goroutine có thể deadlock.
- Ở quy mô nhiều instance, cùng ý tưởng này là cache cục bộ trong mỗi instance, cập nhật bằng cách nạp lại cả bản (chủ đề 31, 32).

**Câu hỏi phỏng vấn:** *"Khi nào RWMutex chậm hơn Mutex?"*
