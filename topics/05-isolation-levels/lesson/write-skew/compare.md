| Cách | Lost update (bài 1) | Write skew (bài này) |
|---|---|---|
| `READ COMMITTED` | sai | sai |
| `REPEATABLE READ` | đúng, phải thử lại | **sai** |
| `SERIALIZABLE` | đúng, phải thử lại | đúng, phải thử lại |
| `FOR UPDATE` | đúng | đúng, nếu khóa đủ dòng |
