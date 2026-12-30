# Basketballturnier

Small app to display results of an electronic arcade basketball tournament.


## Setup

If you use nginx as a frontend, disable buffering and set longer timeouts

```
location ... {
    proxy_buffering off;

    proxy_read_timeout 24h;
    proxy_send_timeout 24h;
}
```




## License

MIT
