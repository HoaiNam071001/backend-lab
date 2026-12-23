- **Không JOIN hai bảng con một-nhiều trong cùng một câu** rồi dùng `SUM` hoặc `COUNT`.
- Khi viết báo cáo, thử với dữ liệu có **ít nhất 2 dòng ở mỗi bảng con**. Dữ liệu một-một giấu hết lỗi.
- Thấy `SELECT DISTINCT` thêm vào để "cho hết trùng" là dấu hiệu đang che lỗi này.

**Câu hỏi phỏng vấn:** *"Báo cáo doanh thu cao hơn thực tế, câu SQL có ba bảng JOIN với nhau. Bạn kiểm tra gì?"*
