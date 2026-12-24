```go
var phoneRe = regexp.MustCompile(phonePattern)   // biên dịch một lần lúc chương trình bật

func maskPhone(line string) string {
    return phoneRe.ReplaceAllString(line, "**********")
}
```

👉 Nhanh gấp **khoảng 5 lần**, chỉ bằng cách dời một dòng.

Để ý: `Compile` chỉ chiếm khoảng 35% trong bảng, sao bỏ nó đi lại được 5 lần? Vì CPU profile đếm **mọi** nhân. `Compile` tạo ra rất nhiều rác, và rác đó làm GC cùng phần còn lại của runtime bận rộn ở các nhân khác. Bỏ nguồn rác thì phần đó cũng giảm theo.

Bài học thêm: thấy nhiều `runtime.gc...` hay `runtime.mallocgc` thì đừng tìm cách sửa GC. Tìm **ai đang xả rác**.
