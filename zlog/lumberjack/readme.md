# lumberjack

## 说明
复制自：[https://github.com/natefinch/lumberjack/tree/v2.0](https://github.com/natefinch/lumberjack/tree/v2.0)  
相比原版仅修改：  
1. 滚动时，新建的文件新增：os.O_APPEND flag（line：237）, 避免操作系统本身有滚动时，可能导致的空洞文件问题。  
2. 单次写入大小超过文件大小时丢日志问题（line：141-145）
