Rất nhiều dữ liệu trong service được **đọc liên tục nhưng hiếm khi đổi**: cấu hình, feature flag, bảng giá, cache danh mục. Mỗi request đọc vài lần; vài phút mới có một lần cập nhật.

Dùng `sync.Mutex` thì đúng, nhưng mỗi lần đọc cũng phải xếp hàng, dù **các lần đọc không hề xung đột nhau**. Hai người cùng đọc thì có hại gì đâu?

Bài này so ba cách. Cả ba đều đúng; chỉ khác nhau ở tốc độ, và kết quả có chỗ bất ngờ.
