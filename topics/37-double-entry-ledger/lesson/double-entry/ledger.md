Không lưu số dư. Lưu **từng lần tiền di chuyển**, mỗi lần gồm nhiều dòng cộng lại bằng 0:

| journal | account | amount |
|---|---|---|
| 35 | An | −10.000 |
| 35 | Bình | +10.000 |

Và để database tự kiểm tra lúc `COMMIT`:

```sql
CREATE CONSTRAINT TRIGGER balanced AFTER INSERT ON entries
    DEFERRABLE INITIALLY DEFERRED        -- đợi tới COMMIT, khi đã đủ mọi dòng
    FOR EACH ROW EXECUTE FUNCTION check_balanced();
```

👉 **Không mất đồng nào.** 14 lần tính sai phí bị từ chối ngay tại chỗ: `bút toán 35 không cân`. Lỗi hiện ra lúc 10 giờ sáng ở đúng dòng code gây ra nó, thay vì cuối tháng trong file Excel.

Muốn thu phí thật thì ghi **ba** dòng: An −10.000, Bình +9.000, Doanh thu phí +1.000. Quên dòng thứ ba là không ghi được.

Bảng này **chỉ thêm, không sửa, không xóa**, cũng do trigger chặn. Ghi nhầm thì ghi thêm một bút toán ngược lại, như kế toán vẫn làm.
