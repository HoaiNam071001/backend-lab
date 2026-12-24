| Cách | Bộ nhớ đã xin | Số lần xin | GC | Thời gian |
|---|---|---|---|---|
| `+=` | 513 MB | 9.921 | 206 lần | 100 ms |
| `Builder` | 0,9 MB | 24 | 0 | 1 ms |
| `Builder` + `Grow` | 0,2 MB | 2 | 0 | dưới 1 ms |

Bước nhảy lớn là từ dòng 1 sang dòng 2. Dòng 3 là phần thưởng thêm, đáng làm khi biết trước kích thước.
