# Tag Merge

WordPress 博客历史标签的精确名称碰撞修复、全语言翻译组清理及历史 URL 跳转导出工具。

自 P0 共享基础设施改造起，唯一的术语翻译、名称匹配、中文基准合并、文章关系迁移和可恢复日志实现位于 [wordpress-ai-translation-pipeline](https://github.com/shuijingwan/wordpress-ai-translation-pipeline) 的 `swq-multilingual-relations.php`。

本仓库保留历史维护入口说明，以及根据完成的合并日志生成多域名 Nginx 跳转规则的 Go 工具。原先使用百度翻译、Slug 索引、复制中文占位标签、英文字符检测及中英两次删除的执行路径已退役。历史实现保存在 Git 历史中，生产已有 Nginx 规则无需随本次代码改造而覆盖。

## 共享维护入口

必须先在隔离 WordPress 实例安装翻译流水线主仓库中的共享 MU Plugin。以下命令均在使用正确 WordPress 路径及管理员 `--user` 的 WP-CLI 会话中执行。

预览目标语言缺失标签（默认无模型调用、无标签写入）：

```sh
wp swq multilingual translate-terms --taxonomy=post_tag --source=zh --target=ja --user=<id>
```

指定有限的源标签 ID、`--execute` 才执行翻译。可以使用 `--model=<slug>` 调用 SlyTranslate 已配置的模型。

历史同名目标标签的合并预览：

```sh
wp swq multilingual merge-tags 100 200 --target=ja --name='正式目标语言名称' --user=<id>
```

预览输出包含完整语言组、删除对象、受影响文章既有标签、实际旧 URL 和目标 URL，以及按当前数据计算的 `id`。可使用 `--preferred-zh=<id>` 明确保留中文标签。确认预览后，在获得相应数据修改授权的环境中，以 `--plan=<preview-id>` 执行同一命令。预览变化会拒绝执行。

中断后使用 `wp swq multilingual resume-merge <plan-id> --user=<id>`。完成的日志可通过该命令再次读取；复用已有日志不会重新合并。数据库中的未完成日志必须先验收并恢复。异常数据缺少中文基准时，需要人工确认数据状态。

## URL 跳转导出

共享 MU Plugin 在删除前保存实际旧 URL 对应的目标 URL，并为不存在的旧地址提供 301 跳转。该 Go 工具消费同一份已完成日志，可为 Nginx 生成独立的多域名、精确路径规则候选。

```sh
# completed-journal.json 来自已经完成的共享命令输出
go run ./cmd/nginx-redirect completed-journal.json > nginx-multilingual-tag-redirects.conf
go test ./...
```

支持提供多份完成日志，检测冲突和循环并收敛跳转链。生成器不连接 WordPress、模型或生产服务器。导出结果需要与已有生产 map 和 server 跳转优先级逐项核对，并通过独立的生产部署授权后使用。

## 许可证

历史代码及许可证沿用本仓库原有 Git 历史。
