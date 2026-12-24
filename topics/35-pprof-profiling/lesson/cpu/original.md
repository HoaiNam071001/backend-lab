👉 Bấm **Chạy** rồi đọc phần nhật ký. Đó là CPU profile thật của lần chạy vừa xong:

```
43.5%  maskCompileEachTime
35.1%  regexp.Compile            ← ở đâu ra vậy?
13.6%  runtime.gcBgMarkWorker    ← GC dọn rác
 7.8%  prefixSprintf             ← nghi phạm của chúng ta
```

Thủ phạm là `regexp.Compile`, nằm khuất bên trong `maskPhone`:

```go
func maskPhone(line string) string {
    return regexp.MustCompile(phonePattern).ReplaceAllString(line, "**********")
}
```

Mỗi dòng log lại **biên dịch cùng một regex** từ đầu. Nhìn ở vòng lặp thì không thấy, vì nó nấp sau một lời gọi hàm trông rất vô tội.

Mỗi lần chạy số phần trăm lệch nhau vài điểm, vì profile là lấy mẫu. Thứ tự thì ổn định.
