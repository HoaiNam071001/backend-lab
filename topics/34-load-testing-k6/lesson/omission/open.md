Gửi đúng lịch, 100 cái mỗi giây, dù server có trả lời hay không. Thời gian tính từ lúc **đáng lẽ phải gửi**. Gọi là **vòng mở** (open loop).

👉 p99 = **1.830 ms**, ghi nhận **212** request chậm.

Người dùng thật là vòng mở: họ không biết server đang bận, và không ai hẹn nhau chờ.

Với k6 thì chọn executor theo tốc độ tới:

```js
export const options = {
  scenarios: {
    that: {
      executor: 'constant-arrival-rate',   // vòng mở
      rate: 100, timeUnit: '1s', duration: '20s',
      preAllocatedVUs: 50, maxVUs: 500,
    },
  },
  thresholds: { http_req_duration: ['p(99)<200'], dropped_iterations: ['count==0'] },
};
```

`dropped_iterations` lớn hơn 0 nghĩa là k6 không gửi kịp, và bạn lại đang bị giấu.
