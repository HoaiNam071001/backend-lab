Bài trước mức này cứu được, vì hai bên cùng sửa **một dòng**. Ở đây hai người sửa hai dòng khác nhau, nên Postgres không thấy có gì tranh chấp.

👉 Vẫn sai **20 trên 20** vòng, và **0** lỗi `40001`.

Đây là cái bẫy: nâng lên `REPEATABLE READ`, thấy lost update hết, tưởng là an toàn với mọi thứ.
