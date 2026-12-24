| Cách | Object còn sống | RAM | Một lần GC |
|---|---|---|---|
| Slice con trỏ, 1 triệu | 2 triệu | 46 MB | 12 ms |
| Slice phẳng, 1 triệu | gần 0 | 23 MB | 0,6 ms |
| Slice con trỏ, 3 triệu | 6 triệu | 137 MB | 25 ms |
| Slice phẳng, 3 triệu | gần 0 | 69 MB | 0,7 ms |

Dòng 1 và 3: GC chậm dần theo số object. Dòng 2 và 4: gần như đứng yên.
