# Tag Merge

WordPress 博客历史标签的精确名称碰撞修复及全语言翻译组清理的维护入口。

自 P0 共享基础设施改造起，唯一的术语翻译、名称匹配、中文基准合并、文章关系迁移和可恢复日志实现位于 [wordpress-ai-translation-pipeline](https://github.com/shuijingwan/wordpress-ai-translation-pipeline) 的 `swq-multilingual-relations.php`。

本仓库保留历史维护入口说明。原先使用百度翻译、Slug 索引、复制中文占位标签、英文字符检测及中英两次删除的执行路径已退役。历史实现保存在 Git 历史中，P6 起退役标签历史 URL 301 与 Nginx 专用导出工具。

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

预览输出包含完整语言组、删除对象、受影响文章既有标签、仅用于缓存失效的旧归档地址，以及按当前数据计算的 `id`。可使用 `--preferred-zh=<id>` 明确保留中文标签。确认预览后，在获得相应数据修改授权的环境中，以 `--plan=<preview-id>` 执行同一命令。预览变化会拒绝执行。

中断后使用 `wp swq multilingual resume-merge <plan-id> --user=<id>`。完成的日志可通过该命令再次读取；复用已有日志不会重新合并。数据库中的未完成日志必须先验收并恢复。异常数据缺少中文基准时，需要人工确认数据状态。

## 标签历史 URL

P6 正式使用 WordPress 原生归档路由。失效标签 URL 允许返回 404；有效标签保持访问。旧标签 ID 别名、文章迁移、完整翻译组及合并日志继续由主仓库维护。既有完成日志保留历史事实。

## 许可证

历史代码及许可证沿用本仓库原有 Git 历史。
