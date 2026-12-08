import { createI18n } from 'vue-i18n'

const saved = localStorage.getItem('raspro_lang') || 'zh-CN'

export const messages = {
  'zh-CN': {
    common: {
      confirm: '确认', cancel: '取消', search: '搜索', keyword: '关键词',
      create: '新建', edit: '编辑', delete: '删除', save: '保存',
      actions: '操作', loading: '加载中……', logout: '退出登录',
      resetPwd: '重置密码', status: '状态', createdAt: '创建时间', note: '备注',
      total: '共 {n} 条', success: '操作成功', failed: '操作失败', close: '关闭', noData: '暂无数据', export: '导出 CSV'
    },
    status: { enabled: '正常', disabled: '已禁用', online: '在线', offline: '离线' },
    nav: {
      dashboard: '仪表盘', users: '用户管理', peers: '设备管理',
      auditConn: '连接审计', auditFile: '文件审计', loginLogs: '登录日志',
      settings: '服务器设置', addressBooks: '共享地址簿', deviceGroups: '设备分组'
    },
    ab: {
      title: '共享地址簿', name: '名称', owner: '归属用户', count: '-',
      newCol: '新建集合', colName: '集合名称', user: '用户 ID',
      delCol: '确定删除集合「{name}」吗？其中的条目与共享规则将一并删除。',
      rules: '共享规则', newRule: '添加规则', targetUser: '授权给（用户 ID）',
      ruleLevel: '权限', rule1: '只读', rule2: '读写', rule3: '完全控制',
      delRule: '确定移除该授权吗？', devices: '设备', copyLink: '复制链接'
    },
    groups: {
      title: '设备分组', name: '分组名', count: '设备数',
      newName: '新建分组', groupName: '分组名称',
      delGroup: '确定删除分组「{name}」吗？组内设备将变为未分组。',
      assign: '分组', noGroup: '未分组',
      sortCount: '按设备数', sortOnline: '按在线数', sortName: '按名称'
    },
    login: { title: '登录管理后台', username: '用户名', password: '密码', submit: '登录', error: '用户名或密码错误' },
    setup: {
      title: '欢迎使用 Rustdesk Api Server Pro',
      subtitle: '三步完成初始化：确认前提 → 创建管理员 → 配置服务器',
      step1: '开始之前', step2: '管理员账户', step3: '服务器配置',
      introDesc: '这个向导会依次完成三件事，全部填完后系统即可投入使用：',
      introItem1: '确认已部署 hbbs / hbbr，并知道它们的主机地址与端口',
      introItem2: '确认防火墙已放行 ID、中继与 API 端口',
      introItem3: '（可选）准备 SMTP 邮箱，用于发送验证码与系统通知',
      introWarn: '端口号请与 hbbs / hbbr 实际监听保持一致，填错会导致客户端无法连接。',
      start: '开始配置', prev: '上一步', next: '下一步', finish: '完成安装',
      username: '管理员用户名',
      password: '管理员密码（至少 6 位）',
      confirmPwd: '再次输入密码',
      email: '邮箱（可选）', emailTip: '用于接收系统通知，可留空',
      submit: '初始化系统',
      mismatch: '两次输入的密码不一致',
      usernameTip: '至少 2 个字符',
      done: '初始化完成，正在进入系统……',
      serverTip: '以下地址与端口会下发给客户端，请按实际部署填写（不会预置默认端口）。',
      idServer: 'ID 服务器', relayServer: '中继服务器', relayTip: '留空表示与 ID 服务器同机',
      apiServer: 'API 服务器', key: '服务器公钥（可选）', keyTip: 'hbbs 以 -k 启动时填写',
      port: '端口',
      smtpHost: 'SMTP 主机', smtpPort: 'SMTP 端口', smtpSsl: 'SSL',
      smtpUser: 'SMTP 账号', smtpPass: 'SMTP 密码/授权码', smtpFrom: '发件人',
      retention: '日志保留天数（0 = 永久）', registration: '开放自助注册（需要邮件）',
      advanced: '邮件与高级设置（可选）',
      needIdServer: '请填写 ID 服务器地址与端口', needApiServer: '请填写 API 服务器地址与端口',
      deliverKey: '下发服务器公钥',
      deliverKeyTip: '关闭后客户端拿不到公钥，登录态不会触发安全握手',
      deliverKeyOff: '已关闭公钥下发：主控端登录后也能正常发起连接，但客户端不再校验服务器签名。请同步去掉 hbbs 启动参数中的 -k，否则客户端会连不上。'
    },
    dash: {
      users: '用户数', peers: '设备总数', online: '在线设备', todayConns: '今日连接审计',
      todayLogins: '今日登录', version: '服务版本', serverInfo: '服务器配置',
      idServer: 'ID 服务器', relayServer: '中继服务器', apiServer: 'API 服务器', key: '公钥',
      trend: '活跃趋势', osDist: '设备平台分布', onlineRate: '实时在线率', quick: '快捷操作',
      uptime: '运行时长', dbSize: '数据库大小', activity: '最新动态',
      conns: '连接', logins: '登录', files: '文件传输'
    },
    appearance: {
      dark: '深色模式', light: '浅色模式', searchTip: '搜索页面…',
      themeColor: '主题色', sidebar: '侧栏折叠'
    },
    users: {
      title: '用户管理', username: '用户名', email: '邮箱', isAdmin: '管理员', devices: '设备',
      newTitle: '新建用户', pwdTip: '密码至少 6 位，留空表示不修改',
      delConfirm: '确定删除用户 {name} 吗？其登录令牌将一并吊销，名下设备将变为未分配。',
      cannotDelSelf: '不能删除当前登录账户',
      bindDevices: '绑定设备（可选）', bindDevicesTip: '选择要归属该用户的设备',
      batchEnable: '批量启用', batchDisable: '批量禁用', batchDelete: '批量删除'
    },
    peers: {
      title: '设备管理', peerId: '设备 ID', hostname: '主机名', os: '系统',
      username: '系统用户', version: '客户端版本', owner: '归属用户', unassigned: '未分配',
      lastOnline: '最后在线', ip: 'IP', delConfirm: '确定删除设备 {id} 吗？',
      tag: '标签色', color: '颜色', noColor: '清除颜色',
      batchDelete: '确定删除选中的 {n} 台设备吗？',
      batchGroupTip: '输入分组 ID（0 = 未分组）', batchOwnerTip: '输入用户 ID（0 = 未分配）'
    },
    audit: {
      connTitle: '连接审计', fileTitle: '文件审计',
      peerId: '被控设备', fromPeer: '发起方', fromName: '发起方名称', ip: 'IP',
      connId: '连接 ID', sessionId: '会话 ID', closeTime: '结束时间', path: '路径', num: '文件数',
      successRate: '连接成功率', durationDist: '连接构成', duration: '时长',
      attempted: '尝试连接', established: '成功建立', closed: '已关闭', failed: '失败',
      notLogged: '未登录', to: '至', startDate: '开始日期', endDate: '结束日期',
      fileTrend: '文件传输趋势', fileTop: '设备传输排行'
    },
    logs: { title: '登录日志', user: '用户', ip: 'IP', platform: '平台', deviceId: '设备 ID', time: '时间',
      dist: '登录来源分布', suspicious: '可疑 IP（24h）', count: '次数',
      noSuspicious: '暂无可疑登录', abnormal: '异常' },
    settings: {
      title: '服务器设置', saveTip: '保存后立即生效（客户端配置下发接口同步更新）',
      serverInfo: '服务器信息', healthTitle: '连接自检结果', saved: '已保存',
      retention: '日志保留天数（0 = 永久保留，自动清理每小时执行）',
      registration: '开放自助注册（需要邮件）',
      smtpTitle: 'SMTP 邮件设置', smtpHost: 'SMTP 主机', smtpPort: '端口（465=SSL）',
      smtpUser: '账号', smtpPass: '密码/授权码', smtpFrom: '发件人',
      passKept: '已保存，留空或保持掩码表示不修改', passEmpty: '未设置',
      testMail: '发送测试邮件', testTo: '收件邮箱', mailSent: '测试邮件已发送',
      copy: '复制', copied: '已复制', copyFail: '复制失败',
      qr: '生成配置二维码', qrTip: '扫码快速获取服务器配置', qrEmpty: '请先填写服务器配置',
      check: '连接自检', advanced: '高级设置',
      deliverKey: '下发服务器公钥',
      deliverKeyTip: '关闭后客户端拿不到公钥，登录态不会触发安全握手',
      deliverKeyOff: '已关闭公钥下发：主控端登录后也能正常发起连接，但客户端不再校验服务器签名。请同步去掉 hbbs 启动参数中的 -k，否则客户端会连不上。',
      smtpStep1: '服务器', smtpStep2: '账号', smtpStep3: '发件人'
    },
    auto: { refresh: '自动刷新（30 秒）' },
    lang: 'English'
  },
  en: {
    common: {
      confirm: 'Confirm', cancel: 'Cancel', search: 'Search', keyword: 'Keyword',
      create: 'Create', edit: 'Edit', delete: 'Delete', save: 'Save',
      actions: 'Actions', loading: 'Loading…', logout: 'Sign out',
      resetPwd: 'Reset password', status: 'Status', createdAt: 'Created at', note: 'Note',
      total: '{n} records', success: 'Success', failed: 'Failed', close: 'Close', noData: 'No data', export: 'Export CSV'
    },
    status: { enabled: 'Enabled', disabled: 'Disabled', online: 'Online', offline: 'Offline' },
    nav: {
      dashboard: 'Dashboard', users: 'Users', peers: 'Devices',
      auditConn: 'Connection Audit', auditFile: 'File Audit', loginLogs: 'Login Logs',
      settings: 'Server Settings', addressBooks: 'Shared Address Books', deviceGroups: 'Device Groups'
    },
    ab: {
      title: 'Shared Address Books', name: 'Name', owner: 'Owner', count: '-',
      newCol: 'New Collection', colName: 'Collection name', user: 'User ID',
      delCol: 'Delete collection "{name}"? Its peers and share rules will be removed too.',
      rules: 'Share Rules', newRule: 'Add Rule', targetUser: 'Grant to (user ID)',
      ruleLevel: 'Permission', rule1: 'Read', rule2: 'Read/Write', rule3: 'Full Control',
      delRule: 'Remove this rule?', devices: 'Devices', copyLink: 'Copy link'
    },
    groups: {
      title: 'Device Groups', name: 'Group', count: 'Devices',
      newName: 'New Group', groupName: 'Group name',
      delGroup: 'Delete group "{name}"? Devices will become ungrouped.',
      assign: 'Assign', noGroup: 'Ungrouped',
      sortCount: 'By device count', sortOnline: 'By online', sortName: 'By name'
    },
    login: { title: 'Sign in to Console', username: 'Username', password: 'Password', submit: 'Sign in', error: 'Incorrect username or password' },
    setup: {
      title: 'Welcome to Rustdesk Api Server Pro',
      subtitle: 'Three steps: prerequisites → administrator → server config',
      step1: 'Before you start', step2: 'Administrator', step3: 'Server',
      introDesc: 'The wizard completes three things; the console is ready once you finish:',
      introItem1: 'hbbs / hbbr are deployed and you know their host and ports',
      introItem2: 'Firewall allows the ID, relay and API ports',
      introItem3: '(Optional) an SMTP mailbox for verification codes and notices',
      introWarn: 'Ports must match what hbbs / hbbr actually listen on, or clients cannot connect.',
      start: 'Get started', prev: 'Back', next: 'Next', finish: 'Finish setup',
      username: 'Admin username',
      password: 'Admin password (min 6 chars)',
      confirmPwd: 'Confirm password',
      email: 'Email (optional)', emailTip: 'For system notices; may be left empty',
      submit: 'Initialize',
      mismatch: 'Passwords do not match',
      usernameTip: 'At least 2 characters',
      done: 'Initialized. Entering console…',
      serverTip: 'These addresses and ports are handed to clients — fill them as actually deployed (no default ports are preset).',
      idServer: 'ID Server', relayServer: 'Relay Server', relayTip: 'Leave empty to use the ID host',
      apiServer: 'API Server', key: 'Server public key (optional)', keyTip: 'Fill when hbbs starts with -k',
      port: 'Port',
      smtpHost: 'SMTP Host', smtpPort: 'SMTP Port', smtpSsl: 'SSL',
      smtpUser: 'SMTP User', smtpPass: 'SMTP Password', smtpFrom: 'From',
      retention: 'Log retention days (0 = forever)', registration: 'Enable self-service registration (needs mail)',
      advanced: 'Mail & advanced settings (optional)',
      needIdServer: 'ID server host and port are required', needApiServer: 'API server host and port are required',
      deliverKey: 'Deliver server public key',
      deliverKeyTip: 'When off, clients get no key and skip the secure handshake',
      deliverKeyOff: 'Public key delivery is off: signed-in controllers can connect again, but clients no longer verify server signatures. Also remove -k from the hbbs command line, otherwise clients fail to connect.'
    },
    dash: {
      users: 'Users', peers: 'Devices', online: 'Online devices', todayConns: "Today's connections",
      todayLogins: "Today's logins", version: 'Version', serverInfo: 'Server configuration',
      idServer: 'ID Server', relayServer: 'Relay Server', apiServer: 'API Server', key: 'Public Key',
      trend: 'Activity trend', osDist: 'Platform distribution', onlineRate: 'Online rate', quick: 'Quick actions',
      uptime: 'Uptime', dbSize: 'Database size', activity: 'Recent activity',
      conns: 'Connections', logins: 'Logins', files: 'Files'
    },
    appearance: {
      dark: 'Dark mode', light: 'Light mode', searchTip: 'Search pages…',
      themeColor: 'Theme color', sidebar: 'Collapse sidebar'
    },
    users: {
      title: 'User Management', username: 'Username', email: 'Email', isAdmin: 'Admin', devices: 'Devices',
      newTitle: 'Create User', pwdTip: 'Min 6 chars; leave empty to keep unchanged',
      delConfirm: 'Delete user {name}? Tokens will be revoked and devices unassigned.',
      cannotDelSelf: 'Cannot delete current account',
      bindDevices: 'Bind devices (optional)', bindDevicesTip: 'Select devices to assign to this user',
      batchEnable: 'Enable selected', batchDisable: 'Disable selected', batchDelete: 'Delete selected'
    },
    peers: {
      title: 'Device Management', peerId: 'Device ID', hostname: 'Hostname', os: 'OS',
      username: 'OS User', version: 'Client Version', owner: 'Owner', unassigned: 'Unassigned',
      lastOnline: 'Last Online', ip: 'IP', delConfirm: 'Delete device {id}?',
      tag: 'Color', color: 'Color', noColor: 'Clear color',
      batchDelete: 'Delete {n} selected devices?',
      batchGroupTip: 'Enter group ID (0 = ungrouped)', batchOwnerTip: 'Enter user ID (0 = unassigned)'
    },
    audit: {
      connTitle: 'Connection Audit', fileTitle: 'File Audit',
      peerId: 'Controlled Device', fromPeer: 'Initiator', fromName: 'Initiator Name', ip: 'IP',
      connId: 'Conn ID', sessionId: 'Session ID', closeTime: 'Close Time', path: 'Path', num: 'Files',
      successRate: 'Success rate', durationDist: 'Connection breakdown', duration: 'Duration',
      attempted: 'Attempted', established: 'Established', closed: 'Closed', failed: 'Failed',
      notLogged: 'Not logged in', to: 'to', startDate: 'Start date', endDate: 'End date',
      fileTrend: 'File transfer trend', fileTop: 'Top devices by files'
    },
    logs: { title: 'Login Logs', user: 'User', ip: 'IP', platform: 'Platform', deviceId: 'Device ID', time: 'Time',
      dist: 'Login source distribution', suspicious: 'Suspicious IPs (24h)', count: 'Count',
      noSuspicious: 'No suspicious logins', abnormal: 'Abnormal' },
    settings: {
      title: 'Server Settings', saveTip: 'Takes effect immediately; server-config API updates too',
      serverInfo: 'Server Info', healthTitle: 'Health Check Result', saved: 'Saved',
      retention: 'Log retention days (0 = keep forever; cleanup runs hourly)',
      registration: 'Enable self-service registration (requires mail)',
      smtpTitle: 'SMTP Mail Settings', smtpHost: 'SMTP Host', smtpPort: 'Port (465 = SSL)',
      smtpUser: 'Username', smtpPass: 'Password / App code', smtpFrom: 'From address',
      passKept: 'Saved; leave masked or empty to keep unchanged', passEmpty: 'Not set',
      testMail: 'Send test email', testTo: 'To mailbox', mailSent: 'Test email sent',
      copy: 'Copy', copied: 'Copied', copyFail: 'Copy failed',
      qr: 'Generate config QR', qrTip: 'Scan to get server config', qrEmpty: 'Fill server config first',
      check: 'Health check', advanced: 'Advanced',
      deliverKey: 'Deliver server public key',
      deliverKeyTip: 'When off, clients get no key and skip the secure handshake',
      deliverKeyOff: 'Public key delivery is off: signed-in controllers can connect again, but clients no longer verify server signatures. Also remove -k from the hbbs command line, otherwise clients fail to connect.',
      smtpStep1: 'Server', smtpStep2: 'Account', smtpStep3: 'Sender'
    },
    auto: { refresh: 'Auto refresh (30s)' },
    lang: '简体中文'
  }
}

const i18n = createI18n({
  legacy: false,
  locale: saved,
  fallbackLocale: 'zh-CN',
  messages
})

export function switchLang(lang) {
  i18n.global.locale.value = lang
  localStorage.setItem('raspro_lang', lang)
  document.documentElement.lang = lang === 'zh-CN' ? 'zh-CN' : 'en'
}

export default i18n
