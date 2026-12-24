Xuất báo cáo CSV 5.000 dòng. File ra dài 204 KB. Code thì ai cũng từng viết:

```go
out := ""
for _, r := range rows {
    out += r.String()
}
```

Chuỗi trong Go **không sửa được**. Muốn nối thêm thì phải xin chỗ mới, chép toàn bộ chuỗi cũ sang, rồi vứt chuỗi cũ.

```timeline
{
  "title": "Mỗi vòng lặp chép lại từ đầu",
  "lanes": ["Vòng lặp", "Bộ nhớ", "GC"],
  "mem": {"đã xin (KB)": 0, "out (KB)": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "dòng 1.000", "set": {"out (KB)": 40}},
    {"lane": 1, "kind": "write", "text": "xin 40 KB, chép 40 KB", "set": {"đã xin (KB)": 20000}},
    {"lane": 0, "kind": "write", "text": "dòng 1.001"},
    {"lane": 1, "kind": "write", "text": "lại xin 40 KB, lại chép 40 KB", "note": "Chỉ để thêm 41 ký tự."},
    {"lane": 2, "kind": "info", "text": "dọn chuỗi cũ, liên tục"},
    {"lane": 0, "kind": "write", "text": "dòng 5.000", "set": {"out (KB)": 204, "đã xin (KB)": 525000}}
  ],
  "end": {"ok": false, "text": "513 MB cho một file 204 KB"}
}
```

Như viết nhật ký mà mỗi ngày lại mua cuốn mới, chép tay toàn bộ cuốn cũ sang rồi mới viết thêm một dòng.
