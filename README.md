# go-uniq

复制粘贴改格式改到手酸？这玩意儿一行就搞定。

## 用法

```bash
cat list.txt | go run .          # 全局去重
cat list.txt | go run . -d       # 只合并相邻重复行
cat list.txt | go run . -c       # 去重并统计出现次数
```

默认全局去重，跟顺序无关；`-d` 只压相邻重复，行为类似 unix 的 `uniq`。
