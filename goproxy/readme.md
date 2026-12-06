# goproxy

## 说明
[https://github.com/goproxy/goproxy](https://github.com/goproxy/goproxy) 的简单封装，以支持代理 sum.golang.org

## 程序启动脚本
```shell
#!/bin/bash
#export HTTP_PROXY="http://127.0.0.1:1080"
#export HTTPS_PROXY="http://127.0.0.1:1080"
#export NO_PROXY="localhost,127.0.0.1"
export GOPROXY="https://goproxy.cn,direct"
export GOSUMDB="sum.golang.google.cn"
./goproxy --cache /xxx/xxx/goproxy/cache --gobin /xxx/xxx/go/bin/go --address :5200
```
设置代理是可选的，比如你不用国内镜像时，代理则可以帮助你。

## nginx 配置
```shell
server {
    listen 443 ssl;
    server_name your_server_name;

    client_max_body_size 512m;
    proxy_connect_timeout 15s;
    proxy_send_timeout    300s;
    proxy_read_timeout    300s;
    proxy_request_buffering off;

    location / {
        proxy_pass http://xxx.xxx.xxx.xxx:5200;
        proxy_http_version 1.1;
        proxy_set_header Connection "";

        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto https;
        proxy_set_header X-Forwarded-Host $host;
    }

    ssl_certificate_key /root/.acme.sh/xxx.xxx/xxx.xxx.key;
    ssl_certificate /root/.acme.sh/xxx.xxx/fullchain.cer;
    ssl_session_timeout 5m;
    #ssl_protocols TLSv1.1 TLSv1.2 TLSv1.3;
    ssl_protocols TLSv1.1 TLSv1.2;
    ssl_ciphers EECDH+CHACHA20:EECDH+CHACHA20-draft:EECDH+AES128:RSA+AES128:EECDH+AES256:RSA+AES256::!MD5;
    ssl_prefer_server_ciphers on;
}
```

## Golang 环境配置
```shell
go env -w GOPROXY="https://goproxy.xxx.xxx,direct"
go env -w GOSUMDB="sum.golang.org https://goproxy.xxx.xxx/sumdb/sum.golang.org"
```