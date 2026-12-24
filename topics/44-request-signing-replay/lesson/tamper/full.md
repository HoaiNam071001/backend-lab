```go
func sign(parts ...string) string {
    m := hmac.New(sha256.New, secret)
    for _, p := range parts {
        fmt.Fprintf(m, "%d:%s", len(p), p)     // độ dài đứng trước mỗi phần
    }
    return hex.EncodeToString(m.Sum(nil))
}

want := sign(r.Method, r.URL.Path, r.URL.RawQuery, string(body))
if !hmac.Equal([]byte(got), []byte(want)) { return 401 }
```

👉 **0/5** lọt qua, bản gốc vẫn được nhận.

Hai chi tiết nhỏ mà quan trọng:

**Độ dài đứng trước.** Ghép chuỗi trơn thì `"/pay" + "1" + "00"` và `"/pay" + "10" + "0"` ra cùng một chuỗi, tức là cùng chữ ký cho hai request khác nhau.

**`hmac.Equal`, không phải `==`.** `==` có thể dừng ngay ở ký tự sai đầu tiên. Đo thời gian trả lời thật nhiều lần thì có cơ hội đoán dần từng ký tự của chữ ký đúng. `hmac.Equal` luôn so hết.
