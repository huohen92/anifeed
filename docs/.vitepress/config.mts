import { defineConfig } from 'vitepress'

export default defineConfig({
  lang: 'zh-CN',
  title: 'AniFeed',
  description: '自托管动漫 RSS 自动离线到 115 网盘',
  base: '/',
  cleanUrls: true,
  srcExclude: ['web-ui.md', 'config-files.md', 'dockerhub.md', 'linux-systemd-install.md', 'architecture.md'],
  lastUpdated: true,
  head: [
    ['link', { rel: 'icon', href: '/logo.webp' }],
    ['meta', { name: 'theme-color', content: '#2563eb' }],
    ['meta', { property: 'og:type', content: 'website' }],
    ['meta', { property: 'og:title', content: 'AniFeed 文档' }],
    ['meta', { property: 'og:description', content: '自托管动漫 RSS 自动离线到 115 网盘' }],
  ],
  themeConfig: {
    logo: '/logo.webp',
    siteTitle: 'AniFeed',
    nav: [
      { text: '指南', link: '/guide/getting-started' },
      { text: '配置', link: '/reference/configuration' },
      { text: '常见问题', link: '/faq' },
      { text: 'GitHub', link: 'https://github.com/huohen92/anifeed' },
    ],
    sidebar: [
      {
        text: '开始使用',
        items: [
          { text: '快速开始', link: '/guide/getting-started' },
          { text: 'Docker 部署', link: '/guide/docker' },
          { text: '飞牛 fnOS', link: '/guide/fnos' },
          { text: '首次配置', link: '/guide/first-setup' },
        ],
      },
      {
        text: '核心功能',
        items: [
          { text: '订阅管理', link: '/guide/subscriptions' },
          { text: 'TMDB 与 BGM', link: '/guide/tmdb-bgm' },
          { text: '离线与重命名', link: '/guide/offline-rename' },
          { text: '备用 RSS', link: '/guide/backup-rss' },
          { text: '通知与 Webhook', link: '/guide/notifications' },
          { text: '管理Emby', link: '/guide/emby' },
          { text: 'Tgto 整理联动', link: '/guide/ttd-webhook' },
          { text: 'Telegram 机器人', link: '/guide/telegram' },
          { text: 'AI 助手', link: '/guide/ai' },
        ],
      },
      {
        text: '进阶',
        items: [
          { text: '自动化', link: '/guide/automation' },
          { text: '网络代理', link: '/guide/proxy' },
          { text: '网络、端口与通知渠道', link: '/guide/network' },
          { text: '配置参考', link: '/reference/configuration' },
          { text: '命令行', link: '/reference/cli' },
          { text: '架构说明', link: '/reference/architecture' },
        ],
      },
      {
        text: '其他',
        items: [{ text: '常见问题', link: '/faq' }],
      },
    ],
    socialLinks: [
      { icon: 'github', link: 'https://github.com/huohen92/anifeed' },
    ],
    search: { provider: 'local' },
    outline: { level: [2, 3], label: '本页目录' },
    editLink: {
      pattern: 'https://github.com/huohen92/anifeed/edit/main/docs/:path',
      text: '在 GitHub 编辑此页',
    },
    lastUpdated: {
      text: '最后更新',
      formatOptions: { dateStyle: 'medium', timeStyle: 'short' },
    },
    docFooter: {
      prev: '上一页',
      next: '下一页',
    },
    footer: {
      message: '基于 MIT License 发布',
      copyright: 'Copyright © 2026 AniFeed',
    },
  },
})
