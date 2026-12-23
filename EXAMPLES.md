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
  G_JELLYFIN_HOST      ✓ set (file)
  ...
```

## URL 短链接（Bitly）

需要 `G_BITLY_TOKEN`。

```bash
g shorten https://example.com/very/long/url
```

```
https://bit.ly/4Do9vQD
```

## Jellyfin 文件传输

通过 SCP 把视频传到 Jellyfin 媒体服务器，目标由 `G_JELLYFIN_USER` / `G_JELLYFIN_HOST` / `G_JELLYFIN_DEST` 组合而成。

```bash
g push "1052446.mp4"
```

命令输出：
```
Transferring: 1052446.mp4
        To: user@jellyfin-host:/data/jellyfin/media/movies/
1052446.mp4                100%  1003MB  15.2MB/s   01:06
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

```bash
g accounts            # 随机账号名与密码
g cc 100              # 创建 100MB 的随机文件 cc.txt
g audio "song.mp3"    # 提取音频元数据（需要 ffprobe）
g wubi wo             # 五笔编码查询
g env                 # 查看配置状态
```
