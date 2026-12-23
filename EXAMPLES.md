# 使用示例

## 配置

所有令牌、服务地址都放在 `~/.config/g.env`（模板见仓库根目录 `g.env.example`），不编译进二进制。环境变量同名时优先于文件。

```bash
# 查看配置文件路径、哪些键已设置（不打印值）
g env
```

```
config: /Users/you/.config/g.env
  G_BITLY_TOKEN        ✓ set (file)
  G_DEEPL_AUTH_KEY     ✓ set (file)
  G_INFORM_ENDPOINT    ✓ set (file)
  ...
```

## 翻译（DeepL）

中文自动译成英文，其他语言译成中文。需要 `G_DEEPL_AUTH_KEY`。

```bash
g translate 你好世界          # → Hello, World
g translate "Hello world"     # → 你好，世界
```

## URL 短链接（Bitly）

需要 `G_BITLY_TOKEN`。

```bash
g shorten https://example.com/very/long/url
```

```
https://bit.ly/4Do9vQD
```

## 推送通知

需要 `G_INFORM_ENDPOINT`。

```bash
g notify "部署完成"
g notify --title "CI" --url "https://example.com/build/42" "部署完成"
```

## Jellyfin 文件传输

通过 SCP 把视频传到 Jellyfin 媒体服务器，目标由 `G_JELLYFIN_USER` / `G_JELLYFIN_HOST` / `G_JELLYFIN_DEST` 组合而成。

```bash
g push movie.mp4
```

```
Transferring: movie.mp4
        To: user@jellyfin-host:/data/jellyfin/media/movies/
movie.mp4                100%  1003MB  15.2MB/s   01:06
[ok] transfer complete
```
**注意**：如果未配置 SSH 密钥，执行时会要求输入密码。

## 文件上传

上传文件到你的临时文件传输服务（`G_UPLOAD_ENDPOINT`）并获取下载链接：

```bash
g upload "myfile.zip"
```

示例输出：
```
Uploading: myfile.zip (5.23 MB)
Progress  5.23 MB / 5.23 MB [====================] 100% 2.5 MB/s
[ok] upload complete
     URL: https://transfer.example/d/abc123xyz
  Direct: https://transfer.example/files/abc123xyz/myfile.zip
    Time: 2.1s (2.49 MB/s)
```

## 其他常用命令

### 文件操作
```bash
g cc 100          # 创建 100MB 的随机文件 cc.txt
g find "*.mp4"    # 按名字查找文件
g grep "function" # 搜索文件内容
```

### 文本处理
```bash
g encode "Hello World"   # 字符串混淆编码
g wubi wo                # 五笔编码查询
```

### 音频处理
```bash
g audio "song.mp3"   # 提取音频元数据（需要 ffprobe）
```

### Shell 补全
```bash
g completion bash > /usr/local/etc/bash_completion.d/g   # macOS bash
g completion zsh > ~/.zfunc/_g                           # zsh
```
