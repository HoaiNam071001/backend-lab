| Cách | Request chờ lâu nhất | Migration mất | Request làm được |
|---|---|---|---|
| ALTER thẳng | 1.424 ms | 1.422 ms | 113 |
| lock_timeout + thử lại | 65 ms | 1.563 ms | 6.341 |

Migration lâu hơn một chút và **không sao cả**. Không ai chờ migration, còn người dùng thì có.

Chỉnh `lock_timeout` lên 300 ms: số lần thử ít đi nhưng mỗi lần người dùng khựng lâu hơn. Đây là con số để cân giữa hai bên.
