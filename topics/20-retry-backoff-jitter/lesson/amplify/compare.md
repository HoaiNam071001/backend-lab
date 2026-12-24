| Cách | DB hỏng hẳn | DB lỗi 5% | Người dùng thấy lỗi (khi 5%) |
|---|---|---|---|
| Tầng nào cũng retry | 27 lời gọi | 1,1 | 0 / 1.000 |
| Một tầng | 3 | 1,1 | 0 / 1.000 |
| Một tầng + budget | 1,1 | 1,1 | 0 / 1.000 |

Cột giữa là lý do lỗi này sống lâu: khi hệ thống khỏe, **ba cách giống hệt nhau**. Chỉ tới ngày có sự cố mới khác, và lúc đó là khác 27 lần.
