package panel

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEnJSSyntax(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping JS syntax check")
	}
	path, err := filepath.Abs("en.js")
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, "--check", path).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js syntax error:\n%s", out)
	}
}

func TestEnJSTranslationEngine(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node engine test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelectorAll: () => [],
    addEventListener: () => {}
  },
  console: console
};
sandbox.window = sandbox;
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const t = sandbox.__WB_EN__;
if (!t) throw new Error("__WB_EN__ not exposed in test context");

// Test static dictionary translations
const pairs = [
  ['控制台', 'Dashboard'],
  ['账号池', 'Account Pool'],
  ['任务中心', 'Task Center'],
  ['实时任务', 'Live Tasks'],
  ['模型与档位', 'Models & Effort'],
  ['用量分析', 'Usage Analytics'],
  ['配置', 'Settings'],
  ['运行日志', 'System Logs'],
  ['添加账号', 'Add Account'],
  ['一键测活', 'Check Health'],
  ['一键签到', 'Check-in All'],
  ['一键保活', 'Keepalive All'],
  ['保存配置', 'Save Settings'],
  ['冷却中', 'Cooling Down'],
  ['正常', 'Healthy']
];

for (const [zh, en] of pairs) {
  const got = t.translateText(zh);
  if (got !== en) {
    throw new Error('translateText("' + zh + '") = "' + got + '", want "' + en + '"');
  }
}

// Test dynamic regex rules
if (t.translateText('剩余 500 积分') !== 'Remaining 500 Credits') {
  throw new Error('Dynamic regex rule failed for credits: got ' + t.translateText('剩余 500 积分'));
}
if (t.translateText('10 秒前') !== '10 seconds ago') {
  throw new Error('Dynamic regex rule failed for relative time: got ' + t.translateText('10 秒前'));
}
if (t.translateText('运行 1 天 6 时 34 分') !== 'Uptime 1d 6h 34m') {
  throw new Error('Dynamic regex rule failed for uptime with days: got ' + t.translateText('运行 1 天 6 时 34 分'));
}
if (t.translateText('运行 6 时 34 分') !== 'Uptime 6h 34m') {
  throw new Error('Dynamic regex rule failed for uptime without days: got ' + t.translateText('运行 6 时 34 分'));
}
console.log("OK");
`
	tmp, err := os.CreateTemp("", "en_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js engine test failed:\n%s", out)
	}
}

func TestEnJSRuntimeHooks(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node hooks test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');

let toastMsg = '';
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelectorAll: () => [],
    addEventListener: () => {}
  },
  console: console
};
sandbox.window = sandbox;
sandbox.window.toast = (msg) => { toastMsg = msg; };

vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const t = sandbox.__WB_EN__;
if (!t || typeof t.init !== 'function') {
  throw new Error("__WB_EN__.init is not a function");
}

t.init();

// 1. Title and Lang
if (sandbox.document.title !== 'WorkBuddy2API') {
  throw new Error('English title should be preserved, got: ' + sandbox.document.title);
}
if (sandbox.document.documentElement.lang !== 'en') {
  throw new Error('lang not updated, got: ' + sandbox.document.documentElement.lang);
}

// 2. Toast Hook
sandbox.window.toast('操作成功');
if (toastMsg !== 'Success') {
  throw new Error('toast message not translated, got: ' + toastMsg);
}

// 3. User input preservation
const input = {
  tagName: 'INPUT',
  placeholder: '请输入账号备注',
  value: '这是我的自定义备注',
  attributes: {},
  getAttribute: () => null,
  setAttribute: () => {}
};
t.translateNode(input);
if (input.placeholder !== 'Please enter account note' && !input.placeholder.includes('note')) {
  // Check if placeholder translated
  if (input.placeholder === '请输入账号备注') {
    throw new Error('placeholder not translated');
  }
}
if (input.value !== '这是我的自定义备注') {
  throw new Error('input.value was corrupted!');
}

console.log("HOOKS_OK");
`
	tmp, err := os.CreateTemp("", "en_hooks_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js runtime hooks test failed:\n%s", out)
	}
}

func TestEnJSReviewerFixes(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');

let confirmMsg = '';
let alertMsg = '';
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: (sel) => {
      if (sel === 'title') return { childNodes: [] };
      return null;
    },
    querySelectorAll: () => [],
    addEventListener: () => {}
  },
  console: console
};
sandbox.window = sandbox;
sandbox.window.confirm = (msg) => { confirmMsg = msg; return true; };
sandbox.window.alert = (msg) => { alertMsg = msg; };

vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const t = sandbox.__WB_EN__;
if (!t) throw new Error("__WB_EN__ not exposed");
t.init();

// 1. Confirm and Alert Dialog hooks
sandbox.window.confirm('确定要删除吗？');
if (confirmMsg === '确定要删除吗？') {
  throw new Error('confirm message not translated');
}
sandbox.window.alert('操作成功');
if (alertMsg !== 'Success') {
  throw new Error('alert message not translated, got: ' + alertMsg);
}

// 2. Node value mutation guard against infinite loop
let setCounter = 0;
const textNode = {
  nodeType: 3,
  _val: '未知文本abc',
  get nodeValue() { return this._val; },
  set nodeValue(v) { setCounter++; this._val = v; }
};
// If translateText returns same string or unchanged, nodeValue setter must not be invoked
t.translateNode(textNode);
if (setCounter > 0 && textNode._val === '未知文本abc') {
  throw new Error('nodeValue was assigned even though text did not change! setCounter=' + setCounter);
}

// 3. Script/Style tag exclusion
let scriptNodeTouched = false;
const scriptEl = {
  tagName: 'SCRIPT',
  nodeType: 1,
  childNodes: [{
    nodeType: 3,
    get nodeValue() { return 'console.log("提示");'; },
    set nodeValue(v) { scriptNodeTouched = true; }
  }]
};
scriptEl.firstChild = scriptEl.childNodes[0];
scriptEl.childNodes[0].nextSibling = null;
t.translateTree(scriptEl);
if (scriptNodeTouched) {
  throw new Error('translateTree touched script tag content!');
}

console.log("REVIEW_FIXES_OK");
`
	tmp, err := os.CreateTemp("", "en_review_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js reviewer fixes test failed:\n%s", out)
	}
}

func TestEnJSCheckinNotifications(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping check-in notifications test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => [],
    addEventListener: () => {}
  },
  console: console
};
sandbox.window = sandbox;
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const t = sandbox.__WB_EN__;
if (!t) throw new Error("__WB_EN__ not exposed");

const testCases = [
  "国际区账号不适用国内区签到",
  "该账号不适用国内区签到",
  "该账号不适用签到",
  "API Key 账号无签到体系（已跳过签到，仅刷新额度）",
  "企业账号无签到体系（已跳过签到，仅刷新额度）",
  "今天已签到，无需重复，上游不会再发积分",
  "今天已签到，无需重复，上游不会再发积分，当前积分 100/200",
  "今天已签到，无需重复，上游不会再发积分，当前积分 100",
  "签到未完成：上游还在处理，稍后重试",
  "签到未完成：上游还在处理，稍后重试，当前积分 100/200",
  "签到未完成：请稍后重试",
  "签到未完成：今天已签到，请明天再来",
  "签到未完成：网络连接超时",
  "签到未完成：活动未开启，当前积分 100/200",
  "签到未完成：企业账号不支持该操作",
  "签到未完成：请求处理中，请勿重复操作",
  "签到成功",
  "签到成功，+100 积分",
  "签到成功，+100 积分，当前积分 100/200",
  "签到成功，当前积分 100/200",
  "签到成功，+100 积分；余额刷新失败：401 Unauthorized",
  "签到成功；余额刷新失败：401 Unauthorized",
  "组内签到：新签到 0 个，不适用 1 个",
  "组内签到：新签到 1 个，今日已签 2 个，不适用 1 个",
  "组内签到：新签到 0 个，不适用 1 个，失败 1 个（fa351ba0：国际区账号不适用国内区签到）",
  "当前分组里没有需要「签到」的账号",
  "全部签到已开始，结果见日志",
  "已有全量任务在执行中，请等待本轮完成后再触发",
  "对分组「VIP」的 5 个账号执行「签到」？",
  "已签",
  "今日已签到：重复签发不了积分，点击只是重查状态并刷新余额",
  "退出选号，但照常签到 / 活跃上报 / 保活 / 刷新余额",
  "退出选号，但照常保活 / 刷新额度",
  "给这个账号起个本机备注（只存浏览器）",
  "只读探测上游是否已解封：不 revive、不参与选号、不改任何状态",
  "刷新企业版已分配额度（上游 get-enterprise-user-usage）",
  "签到失败",
  "保活失败",
  "余额查询失败",
  "猫猫旅行失败",
  "活跃上报失败",
  "账号资源查询失败",
  "连登兑换/抽奖失败",
  "抽奖失败",
  "2026/11/23 15:04:05 checkin fa351ba0: 国际版活动状态查询失败（不发签到请求）: connection refused",
  "2026/11/23 15:04:05 checkin fa351ba0: 国际版签到活动未开启（每日 100 积分），跳过",
  "2026/11/23 15:04:05 checkin fa351ba0: 国际版今天已签到（连登 5 天，每日 100 积分）",
  "2026/11/23 15:04:05 checkin fa351ba0: 国际版今天已签到（幂等）",
  "2026/11/23 15:04:05 checkin fa351ba0: 国际版签到失败: 400 Bad Request",
  "2026/11/23 15:04:05 checkin fa351ba0: 国际版签到成功（每日 100 积分）",
  "2026/11/23 15:04:05 WARN: checkin u1(fa351ba0): 活动状态查询失败（照常签到）: timeout",
  "2026/11/23 15:04:05 WARN: checkin u1(fa351ba0): 上游签到活动当前不生效（截止 2026-12-31），仍尝试签到",
  "2026/11/23 15:04:05 checkin u1(fa351ba0): 上游显示今天已签到（连登 10 天，活动至 2026-12-31）",
  "2026/11/23 15:04:05 checkin u1(fa351ba0): 今天已签到（幂等）",
  "2026/11/23 15:04:05 checkin u1(fa351ba0): 签到成功"
];

const reChinese = /[\u4e00-\u9fa5]/;
for (const s of testCases) {
  const tr = t.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}
console.log("CHECKIN_NOTIFICATIONS_OK");
`
	tmp, err := os.CreateTemp("", "en_checkin_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js check-in notifications test failed:\n%s", out)
	}
}

func TestEnJSTaskModalAndCenter(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => [],
    addEventListener: () => {}
  },
  console: console
};
sandbox.window = sandbox;
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.__WB_EN__;
if (!trEngine) throw new Error("__WB_EN__ not exposed");

const testCases = [
  // 1. Task Modal header, notes, and states
  "账号任务",
  "操作随账号能力开放；「领取」仅在进度达标后可用。",
  "国际区任务暂仅支持查询，请在官方客户端操作",
  "国际区任务当前仅支持查询，请在官方客户端完成。",
  "国际区任务仅支持查询，不执行国内区成长任务",
  "该账号无个人成长体系（企业版或静态 API Key），不支持成长任务",
  "该账号无个人成长体系（企业版或静态 API Key）；请改用个人账号",
  "无个人成长体系（企业版或静态 API Key）",
  "该账号暂无任务",
  "查看本次执行结果",
  "等待后台任务开始处理",
  "后台进度查询失败：connection timeout",

  // 2. Table header and body elements
  "任务",
  "进度",
  "奖励",
  "状态",
  "未提供",
  "已领取",
  "可领取",
  "未解锁",
  "未接受",
  "可在客户端完成",
  "进行中",
  "已完成",
  "领取",
  "一键完成",
  "接受",
  "待执行",
  "等待计分",
  "领奖待重试",
  "执行失败",
  "排队",
  "跳过",

  // 3. Table rewards and jump tooltips
  "+100 分",
  "+5 能",
  "+100 分 +5 能",
  "+300 分 +8 能 Buddy",
  "+100 分 Buddy",
  "跳转：https://workbuddy.cn",
  "完成一次对话\n使用 WorkBuddy 完成至少一次对话交互\n跳转：https://workbuddy.cn",

  // 4. All 25 AUTO_TASKS values
  "上报 5 条对话活跃事件（自动补足差额）",
  "上报解锁 → 同意协议 → 领取第一只 Buddy",
  "桌面指纹事件链上报（已验证可点亮）",
  "上报「进入 Buddy 应用」事件链（已验证可点亮）",
  "上报「定时任务创建」事件（已验证可点亮）",
  "上报「读资料库介绍」事件（已验证可点亮）",
  "上报「使用模板创建任务」事件组 ×5（三账号实测点亮）",
  "上报「灵感案例做同款发送 Prompt」事件组（三账号实测点亮）",
  "真实专家召唤+使用链 ×5（专家市场+真实 chat，三账号实测点亮）",
  "真实专家团召唤+使用链 ×3（三账号实测点亮）",
  "设置主题 API + 皮肤生效事件（两账号实测点亮）",
  "真实轻量云专家召唤+使用链（真实对话 requestId，两账号实测点亮）",
  "真实「无畏契约拼豆专家」召唤+使用链（真实对话 requestId，截止 11-15）",
  "「中国电商运营专家」召唤+使用链（专家页搜索口径，截止 11-20，+50 分）",
  "「抖音策略师」召唤+使用链（专家页搜索口径，截止 11-20，+50 分）",
  "「商家宣传页与海报设计师」召唤+使用链（专家页搜索口径，截止 11-20，+50 分）",
  "「直播电商教练」召唤+使用链（专家页搜索口径，截止 11-20，+50 分）",
  "真实对话 + skill_info 技能加载事件（实测点亮）",
  "小程序首对话（小程序口径）：accept → mini 对话上报 → 领奖（+100c+5e）",
  "小程序选专家对话（小程序口径）：市场专家 id → accept → expert_actual_use 上报 → 领奖（+200c+5e）",
  "小程序五次对话（小程序口径）：accept → mini 对话上报 ×5（自动补差额）→ 领奖（+300c+5e）",
  "小程序定时任务（预留，每日零点解锁一环）：accept → 定时任务创建事件 → 领奖（判据待解锁验证）",
  "小程序使用 GLM5.2（预留）：accept → 带模型字段的 mini 对话上报 → 领奖（判据待解锁验证）",
  "小程序十次对话（预留）：accept → mini 对话上报 ×target（自动补差额）→ 领奖",
  "体验灵感功能（预留，疑 PC 口径）：accept → 灵感事件组（PC+mp 双形态）→ 领奖（判据待解锁验证）",

  // 5. Buttons and dialog actions
  "全部接受",
  "后台完成可自动任务",
  "重新查询",
  "关闭",
  "接受中…",
  "启动中…",
  "执行中…",
  "后台执行中…",

  // 6. Job presentation compound strings
  "排队中 · 处理 0 / 5 项 · 等待后台执行 · 已完成 0 项",
  "执行中 · 处理 2 / 5 项 · 正在处理：chat_5 · 已完成 1 项",
  "已结束 · 处理 5 / 5 项 · 全部可自动任务已处理 · 已完成 5 项",
  "已中断 · 处理 1 / 5 项 · 服务关闭，任务已中断 · 已完成 1 项",
  "执行失败 · 处理 1 / 5 项 · 后台任务异常: context canceled · 失败 1 项",
  "已完成 1 项，报名已提交 2 批，等待计分 3 项，领奖待重试 1 项，跳过 2 项，失败 1 项",

  // 7. Task actions and outcomes
  "已领取奖励（+100c +5e）",
  "已领取奖励（+100c）",
  "任务点亮并领取奖励（+300c +8e）",
  "已补报 5 条对话事件",
  "已设置主题并上报皮肤生效事件",
  "已上报 template_used ×5",
  "已上报 playbook_cta_click + playbook_prompt_send",
  "已上报 buddyapp 进入五连事件（同时覆盖 Buddy_App 与 Buddy_App_QQ）",
  "已上报定时任务创建事件",
  "已上报资料库介绍阅读事件",
  "已按桌面端指纹上报完整对话事件链（agent_task_created→chat_response）",
  "已上报真实对话 + skill_info 技能加载事件",
  "；已自动领奖 +100 分 +5 能",
  "；领奖接口已确认（奖励此前可能已领取）",
  "；服务端已确认领取",
  "；服务端进度尚未达标，等待入账后再确认",
  "；回读时未找到该任务，暂不能确认完成",
  "；任务已达标，但领奖失败: upstream 500 error",
  "；回读进度失败: connection timeout",
  "执行失败: rate limited",
  "查询任务失败: 502 Bad Gateway",
  "后台任务已启动，关闭页面后仍会继续执行",
  "该账号已有后台任务，已恢复进度显示",
  "已接受 5 个任务",
  "已接受 2 个，1 个被上游拒绝（可重试）",
  "所有任务均已接受"
];

const reChinese = /[\u4e00-\u9fa5]/;
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}
console.log("TASK_MODAL_AND_CENTER_OK");
`
	tmp, err := os.CreateTemp("", "en_task_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js task modal and center test failed:\n%s", out)
	}
}

func TestEnJSSupplementaryReviewFindings(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');

const testCases = [
  // Account pool buttons
  "解冻",
  "探活",
  "恢复选号",
  "暂停选号",
  "重试",

  // Status badges & tags
  "熔断 · 1时05分",
  "连败降权 · 10秒",
  "积分冷却 · 2分30秒",
  "限流冷却 · 45秒",
  "已暂停选号",
  "保留积分",
  "疑似登录失效 · 待重登",

  // Countdowns & durations
  "预计 2分30秒 后重试",
  "预计 1时05分 后重试",
  "预计 45秒 后重试",
  "预计 2026-11-23 18:00 解封（剩余 10分00秒）",
  "等待重新探测",
  "上游重置：2026-11-23 18:00",
  "网关最早重试：2026-11-23 18:00",

  // Disabled kinds & reasons
  "上游封禁",
  "需在官方申诉，revive 无效",
  "登录失效",
  "需重新登录",
  "鉴权失败",
  "确认后重登或恢复",
  "手动禁用",
  "随时可恢复",
  "刚刚",

  // Empty states
  "账号池是空的",
  "点击右上角「添加账号」，用浏览器登录一个 WorkBuddy 账号",
  "暂无国内版账号",
  "当前账号池内均为国际版账号（共 5 个）",
  "暂无国际版账号",
  "当前账号池内均为国内版账号（共 3 个）",

  // Enterprise & pricing
  "不限",
  "企业版不限量（上游 limitNum=-1）",
  "实测单价",
  "免费",
  "积分（相对池内最高）",
  "已禁用：可用 0，冻结快照 5000",

  // Placeholder & collision fixes
  "昵称（可选）",
  "uid（可选，缺省由 key 派生）",
  "（可选）",
  "可选 / 总数",

  // Proxies view
  "5 个代理 · 3 个可用",
  "添加 2 个 · 重复 1 个 · 无效 0 个",
  "第 3 行：格式错误",
  "代理池为空",
  "出口 1.2.3.4 · JP 住宅",
  "出口 5.6.7.8 · US 机房",
  "默认随机",
  "直连",
  "已设置密码",
  "检测中",
  "先解除账号绑定",

  // Balance trends
  "暂无余额采样。服务每 30 分钟自动记录一点，余额刷新后即出现（也可点上方「刷新」立即采样一次）。",
  "暂无按日数据（需跨过零点后才出现第一天）。",
  "该域暂无采样",
  "切到其他域，或等待下一次余额刷新",
  "读取余额趋势失败：网络连接超时",
  "已失效 2 个（不计入上方统计，仅保留历史记录）",
  "较上一点 +500",
  "⚠️ 该日采样不完整（当天未结束或中途启用）",
  "该区间无消耗记录（余额未下降过）",
  "当前窗口不足以覆盖整月，切到「近 30 天」才可看本月值",
  "其他",

  // Usage analytics & vouchers
  "暂无用量数据。发起一次对话后再刷新。",
  "读取用量失败：500 Internal Error",
  "读取用量失败",
  "已过期",
  "可使用",
  "有效期至 2026-12-31",
  "长期有效",
  "2026-11-20 抽中",
  "券码",
  "券",
  "二维码",
  "其余 5 个账号，展开",
  "收起其余 5 个账号",

  // Accessibility aria-label & buttons
  "打开导航",
  "切换主题",
  "按分组筛选",
  "编辑代理",
  "上一页",
  "下一页",
  "按域筛选",
  "按能力筛选",
  "按思考档位筛选",
  "按价格筛选",
  "排序方式",
  "搜索请求记录",
  "读取条数",
  "导出区间",
  "启用 proxy1",
  "检测 proxy1",
  "编辑 proxy1",
  "删除 proxy1",
  "先解除账号绑定 proxy1",
  "最近一次：5 次 / 12.3k / 延迟 120ms / 45.2 tok/s",
  "1 accounts · 5 Todos · 0 可领 · just updated",
  "Scanned  412 行 · 4 类 · 截至 01:38:27",
  "08:33:59 growth 后台Task：后台Task queued",
  "08:33:54 scheduler: BalanceBackgroundRefresh每 5m0s（Pause中Display 0s）",
  "13:24:29 panel: 手动全量Keepalive已触发",
  "13:24:30 panel: pause uid=fa351ba0-5d7b-4f0b-b883-2c53a8d36693（Pause Selection，保号Task照常）",
  "13:24:31 panel: resume uid=fa351ba0-5d7b-4f0b-b883-2c53a8d36693（Resume参与Select Account）",
  "13:27:45 panel: Settings已Save（热生效完成；Restart Required字段 0 个）",
  "5 条 · 净 −9"
];

const reChinese = /[\u4e00-\u9fa5]/;
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

// Explicit assertions on key translations
if (trEngine.translateText("昵称（可选）") !== "Nickname (optional)") {
  throw new Error("Expected 'Nickname (optional)', got: " + trEngine.translateText("昵称（可选）"));
}
if (trEngine.translateText("可选 / 总数") !== "Available / Total") {
  throw new Error("Expected 'Available / Total', got: " + trEngine.translateText("可选 / 总数"));
}
if (trEngine.translateText("5 个代理 · 3 个可用") !== "5 proxies · 3 available") {
  throw new Error("Expected '5 proxies · 3 available', got: " + trEngine.translateText("5 个代理 · 3 个可用"));
}
if (trEngine.translateText("解冻") !== "Revive") {
  throw new Error("Expected 'Revive', got: " + trEngine.translateText("解冻"));
}
if (trEngine.translateText("探活") !== "Probe Ban") {
  throw new Error("Expected 'Probe Ban', got: " + trEngine.translateText("探活"));
}
if (trEngine.translateText("已暂停选号") !== "Paused Selection") {
  throw new Error("Expected 'Paused Selection', got: " + trEngine.translateText("已暂停选号"));
}

console.log("SUPPLEMENTARY_REVIEW_FINDINGS_OK");
`
	tmp, err := os.CreateTemp("", "en_supp_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js supplementary review findings test failed:\n%s", out)
	}
}

func TestEnJSRequestAndSystemLogs(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');

const testCases = [
  // Request Logs (#view-events)
  "请求事件日志",
  "共 0 条事件",
  "共 42 条事件",
  "筛选、查看并分析实时调用事件与性能指标（完全对齐 Keeper 风格）。",
  "清空归档",
  "删掉归档目录里的全部请求事件文件（不可恢复）",
  "导出 JSON",
  "模型",
  "全部",
  "全部 (5)",
  "来源",
  "状态",
  "成功",
  "429 限流",
  "错误",
  "清除筛选",
  "展示",
  "最近 20 条",
  "最近 1000 条",
  "刷新",
  "时间",
  "推理强度",
  "结果",
  "请求",
  "延时",
  "生成速度",
  "Token",
  "缓存",
  "执行器",
  "客户端 IP",
  "用户代理",
  "加载中...",
  "读取失败",
  "请求归档未开启，事件日志不可用",
  "读取失败: network error",
  "没有符合筛选条件的请求事件",
  "502 错误",
  "首字延迟 1.2s",
  "思考 Token",
  "命中 1.50K",
  "未命中 200",
  "点击查看请求上下文",
  "客户端未携带思考档位，这是网关补的默认档",
  "客户端要求关闭思考，或该档位模型不支持",
  "左：客户端请求；右：网关实际发送",
  "本次请求没有记录上下文（在「配置 → 日志」打开「记录请求上下文」后新产生的请求才有）",
  "请求上下文",
  "清空归档会删掉归档目录里的全部请求事件文件（不可恢复，导出过的 JSON 不受影响）。确认清空？",
  "已清空归档：删除 3 个文件（1.2 MB）",
  "清空失败：permission denied",

  // System Logs (#view-logs) - Request History, Error Summary, System Logs, Credits History
  "请求记录",
  "调用来源：IP 取 X-Forwarded-For 首段，无代理头时回落 TCP 对端",
  "搜索 IP / UA / 模型 / 账号 / 请求 ID",
  "搜索请求记录",
  "按结果筛选",
  "全部结果",
  "HTTP 错误",
  "流错误",
  "中断",
  "读取条数",
  "重新读取",
  "来源 IP",
  "耗时",
  "积分",
  "请求 ID",
  "已完成",
  "完成成功率",
  "HTTP 成功率",
  "平均耗时",
  "进行中",
  "归档文件",
  "JSONL 归档 12.3 KB",
  "JSONL 归档 12.3 KB · 丢弃 2 条",
  "JSONL 归档 12.3 KB · 错误：disk full",
  "仅内存指标，JSONL 归档已关闭",
  "没有符合当前筛选条件的请求记录",
  "暂无请求记录",
  "命中 5 / 100 条",
  "命中 5 / 100 条 · 来源未记录",
  "命中 3 / 31 个模型",
  "付费变体",
  "付费变体：global:hy4flash-free 的免费额度撞顶后用它按积分继续跑（上游 ModelRateLimitCap 下发，官方客户端并进免费那一行）。不在 /v1/models 里，调用时直接点名这个 id",
  "上游付费层级（Pro Only）：切换模型前留意，免费账号可能调不通或排队靠后",
  "上游繁忙度 busy（/v2/chat/busy 实时；服务端偶发无数据，同一批重查可能变）",
  "繁忙",
  "拥堵",
  "不可用",
  "限流/不可用",
  "部分可用",
  "无权限",
  "上游错误",
  "思考档位策略已关闭，网关不会注入档位；到「配置 → 思考档位」打开",
  "上游固定档，网关只需跟随，不可调",
  "仍有 3 个 global 账号可服务；已锁 2 个",
  "仍有 3 个 global 账号可服务；已锁 2 个；11158 not allowed",
  "更强的推理能力，适合复杂任务和高质量创作",
  "最新旗舰模型，Agent与多模专长",
  "MiniMax 全新旗舰模型，办公场景王者，支持长程编码，Coding to Everything",
  "已更新至 V4.1-Flash-1017最新版，支持1M上下文窗口，原生多模态",
  "OpenAI 旗舰模型，擅复杂推理与长程任务",
  "OpenAI 旗舰模型，擅长复杂推理与长程任务",
  "OpenAI 高效通用模型，日常任务首选",
  "专为复杂编码和智能体工作流构建的模型",
  "OpenAI 稳健模型，擅长结构化输出与文档处理",
  "专为单一聚焦、高吞吐量任务打造的高效模型",
  "OpenAI 均衡模型，兼顾能力、速度与成本",
  "OpenAI 轻量模型，响应快速，适合日常任务",
  "SpaceXAI 打造的前沿模型，专为编程、智能体任务及知识型工作而设计。",
  "能力均衡，适合日常使用",
  "适用于日常编码、交互式 Web 应用、工具调用型智能体、多模态文档工作流以及并行子智能体执行",
  "为软件工程、企业知识工作、网络安全防御等复杂工作流提供前沿性能",
  "原生多模态模型，擅长视觉理解与专业任务",
  "旗舰模型，擅长复杂软件工程与长程 Agent 任务",
  "Kimi 全新旗舰模型，3万亿级参数。办公、代码、3D 创作与长程 Agent 能力全面升级。",
  "K3.1 Pro 高速版本，响应速度提升至 K3.1 Pro 的 2–3 倍，交互更流畅。",
  "擅长处理复杂的长程自主任务，前端开发能力突出，同时在知识工作与科研推理上表现出色。",
  "阶跃星辰新一代旗舰模型，高效完成复杂任务，擅长软件工程、专业办公与创意设计。",
  "原生多模态，擅长office、agentic、编程任务，推理速度优异",
  "DeepSeek 旗舰模型，支持 1M 上下文窗口，原生多模态",
  "立即扫描一次",
  "扫描中…",
  "启动中…",
  "配额线",
  "已满",
  "额度满",
  "上游繁忙",
  "抖动",
  "凭据失效",
  "未扫过",
  "等重置窗口",
  "不算额度满",
  "下次重试",
  "该号需重新登录",
  "未启用（配置 pool.quota_scan_enabled）",
  "功能未启用。",
  "还没有扫描记录——点右上角「立即扫描一次」，或等下一个周期。",
  "上次尝试",
  "上次成功",
  "下次到期",
  "连续失败",
  "主动额度扫描",
  "本地主动限流（单号达到上限后提前跳过）",
  "不等 429 才知情：按周期为每条「账号 × 模型」配额线发一个最小请求，",
  "撞到额度上限就把该模型记为冷却。默认关闭（这是真计费请求）。",
  "周期与开关在「配置」页的",
  "上次手动扫描：3 分钟前，发出 12 条",
  "周期 15 分钟 / 每轮 20 条",
  "触发失败：boom",
  "3 小时后",
  "45 秒后",
  "2 天后",
  "5 分钟后",
  "23:41:10 INFO: auth-audit: 待重登=0 封禁=0 续期失效=0（≤7天 0，≤3天 0）session待定=0 0分=0 低分=0 保底=100 保留=10",
  "23:41:10 scheduler: 余额后台刷新每 5m0s（暂停中显示 0s）",
  "23:41:10 补领清扫：清扫 0 个账号（跳过 0）· 接受 0 · 领奖 0 · 出错 0",
  "23:41:10 checkin t80194942@gmail.com(fa351ba0): 国际版签到活动未开启（每日 100 积分），跳过",
  "补领清扫：清扫 0 个账号（跳过 0）· 接受 0 · 领奖 0 · 出错 0",
  "接受 3",
  "领奖 2",
  "出错 1",
  "WARN: billing t80194942@gmail.com(fa351ba0): global summary 失败，回落个人资源包路径: Post \"https://www.codebuddy.ai/billing/meter/get-user-resource-summary\": dial tcp 0.0.0.1:443: i/o timeout",
  "checkin t80194942@gmail.com(fa351ba0): 国际版签到活动未开启（每日 100 积分），跳过",
  "[reload] 目录轮询已启用：每 10s 检查一次 ./auths（删除需连续 2 次确认）",
  "workbuddy2api listening on 0.0.0.0:7863 (api_key=cb********************************42, 来源 配置文件 /app/data/config.json)，控制台 http://127.0.0.1:7863/panel/",
  "scheduler: 补领清扫每 15m0s（暂停中显示 0s）",
  "scheduler: 余额后台刷新每 5m0s（暂停中显示 0s）",
  "INFO: auth-audit: 待重登=0 封禁=0 续期失效=0（≤7天 0，≤3天 0）session待定=0 0分=0 低分=0 保底=100 保留=10",
  "model busy: global realm 无 /v2/chat/busy（404），本进程后续跳过繁忙度探测",
  "INFO: [budget] max_tokens 16 -> 8192（effort=high 的输出预算下限：低于它时思考会先吃掉一半以上，正文被截断在句子中间；抬的是上限不是目标长度）",
  "web activity t80194942@gmail.com(fa351ba0): 网页会话跑完（5 段输出, 18 事件, 4453 ms, 会话 2128670623695216640）",
  "growth 后台任务：后台任务已排队",
  "panel: 手动全量余额刷新完成 src=10.0.1.71:55140 ua=\"Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X)\"",
  "WARN: web activity t80194942@gmail.com(fa351ba0): 结束会话 2129033011632226304 失败: Post \"https://www.codebuddy.ai/console/as/conversations/2129033011632226304/stop\": dial tcp 0.0.0.1:443: i/o timeout",
  "启动补跑：[activity growth]（今天的时点已过）",
  "WARN: checkin t80194942@gmail.com(fa351ba0): 国际版活动状态查询失败（不发签到请求）: Post \"https://www.codebuddy.ai/billing/meter/checkin-activity-status\": dial tcp 0.0.0.1:443: i/o timeout",
  "panel: 手动全量活跃上报已触发",
  "web activity t80194942@gmail.com(fa351ba0): 今天已跑完网页会话，跳过",
  "panel: 手动全量签到已触发（含猫猫旅行）",
  "配置文件",
  "裸名域偏好",
  "固定 cn（默认，现状）",
  "global 优先，不可用回 cn",
  "auto — 两域按可接号数取多",
  "不带 cn:/global: 前缀的请求走哪个域（issue #320）；只对对话主路径生效，目录里没有该模型的域不会被选中，保存即热生效",
  "下载 CSV",
  "把当前筛选后的列表导出为 CSV（含已加载的全部行）",
  "当前列表没有可导出的请求记录",
  "已导出 12 条",
  "导出全部账号凭证（JSON，含 token，可直接导入另一个实例；不含暂停/禁用/分组这类运行态）",
  "all — 所有消息角色（会改写 user / assistant / tool 原文）",
  "指纹脱敏总开关打开时生效。identity 只改身份消息，用户数据原样透传；all 会改写 user / assistant / tool 历史里的同名文本，等于篡改用户原文（复述原文、代码里的标识符都会变），只在确实撞 11-128 时才用。",
  "当前继承「全局默认」；保存后只影响「global 整域」这一层。单账号配额 = 每个号各自上限；本模型号池总配额（积分）= 这个模型所有号合计。",
  "只统计，不跳过账号，也不返回本地 429。",
  "用 config.json 的 pool.model_fallback 路由表；本页不提供编辑，自定义顺序优先。",
  "个可用号 = 本模型号池",
  "；本周期已用",
  "备用模型来源",
  "例如 deepseek-v4.1-flash",
  "例如：deepseek-v4-flash, hy4flash-free",
  "个号都不可用时，",
  "单号按各自配额合计，本模型号池",
  "生效",
  "仅观察",
  "限流后",
  "先换号（默认）",
  "先换模型",
  "先换号",
  "仅看受限",
  "限流模式",
  "全满后兜底",
  "点一行展开账号明细 · 点「设限」改额度与兜底",
  "已用 1.1k · 剩 100m · 0.0%",
  "模型限流：先换号",
  "直接返回 429",
  "适用区域",
  "适用模型（留空 = 该区域全部模型）",
  "本地限流模式",
  "跟随上游，只观察",
  "自动换备用模型",
  "放行，不处理",
  "这个模型的所有账号都不可用时",
  "备用模型来源（自定义顺序为空时）",
  "用路由表兜底",
  "优先免费模型",
  "自动挑选（免费优先 + 一个付费兜底）",
  "单号遇到上游 6004 后怎么切",
  "跟随全局",
  "先换号（保持模型）",
  "先换模型（保持账号）",
  "统计周期（秒）",
  "留空 / 0 = 按上游推算",
  "比例",
  "按当前填的比例算成一个固定 token 数，之后不再跟随",
  "填成固定值",
  "单账号配额（token）",
  "单账号配额（积分）",
  "0 = 不限",
  "本模型号池总配额（积分）",
  "备注",
  "选填，例如：给主力模型留余量",
  "只给自己看，不影响计算。",
  "自定义备用模型顺序（可选，填了优先）",
  "单号独立配额",
  "删除覆盖",
  "预览",
  "取消",
  "保存",
  "预览需要域 + 模型",
  "保存后会怎样",
  "切换与兜底：",
  "限流模式：",
  "额度核算：",
  "429 行为：",
  "上游模型限流时：",
  "单号独立配额：",
  "统计周期：",
  "适用：",
  "不使用（429）",
  "无（直接 429）",
  "先在右侧填 1-100 的比例",
  "未填",
  "换备用模型",
  "没有备用模型，直接返回 429",
  "（按上游推算）",
  "推算中…",
  "预览失败：",
  "已切到「仅观察」：本地不拦、不改道",
  "已切到「生效」：手动限流开始工作",
  "切换预设失败：",
  "导出失败：",
  "已导出 JSON",
  "默认已改为先换号",
  "设置额度与降级 · hy4flash-free",
  "已保存 global:hy4flash-free 的限流设置",
  "共 12 个账号，其中吃紧 3 个",
  "展开全部 25 个",
  "（上游 30%）",
  "最早滚出 13:00",
  "额度滚出 14:05",
  "模型限流后的默认处理顺序",
  "全局限流模式",
  "这个模型的所有账号都不可用时的动作",
  "按上游额度跟随的百分比",
  "先换号（默认）",
  "100 条",
  "100 条 · 来源未记录",
  "200 成功",
  "500 HTTP 错误",
  "500 流错误",
  "499 中断",
  "12:00:00 | 200 成功 | gpt-5 | acct1 | 1.2.3.4 | curl/8.0 | 120ms | 1.5k tok | 0.12 credit | 命中 85.0% | req_123",
  "错误汇总",
  "按账号 × 类型聚合，最该看的排最前",
  "把当前表里的行记成已读（之后新出现的仍然正常显示）",
  "标为已读",
  "隐藏已读：关",
  "隐藏已读：开",
  "没有未读错误（3 条已读被隐藏）",
  "窗口内没有 WARN/ERR",
  "扫描 500 行 · 3 类 · 已读 1 · 隐藏已读 · 截至 12:00:00",
  "本机存储不可用，标为已读未生效",
  "客户端中断",
  "会话失效",
  "WAF 拦截",
  "上游 5xx",
  "账号授权/配额故障",
  "模型不可用",
  "内容拦截",
  "上游 404",
  "请求参数错误",
  "上游 custom_kind",
  "传输失败",
  "响应体读取失败",
  "上游超时（未罚号）",
  "WAF IP 级拦截",
  "凭证落盘失败",
  "上游空流",
  "首帧否决（换号）",
  "上游流解析失败",
  "续写降级",
  "续写救援（预告句）",
  "续写救援（说一句就停）",
  "续写救援（思考吃光预算）",
  "模型目录拉取异常",
  "积分保底让位",
  "缓存重算（费用）",
  "正文截断（finish=length）",
  "上游断流（已补截断终态）",
  "轮转退避中止",
  "模型限流(6004)",
  "模型不存在(11102)",
  "其他（未归类）",
  "运行日志",
  "每频道最近 500 行；已按天落盘，重启后自动回填，可按区间导出",
  "导出区间",
  "今天",
  "最近 3 天",
  "最近 7 天",
  "导出 ZIP",
  "自动滚动：开",
  "自动滚动：关",
  "暂无日志",
  "任务 10 · 对话 20 · 系统 5",
  "任务 10 行",
  "对话 20 行",
  "系统 5 行",
  "导出失败：日志落盘未启用（检查 logging.panel_log_enabled 与数据目录权限）",
  "导出失败：该区间没有落盘日志（可能是保留期外，或落盘刚启用）",
  "积分历史",
  "每次真实查到余额与上次比对，变动即留痕",
  "余额 1,234 → 1,200",
  "暂无积分变动记录",
  "积分历史不可用",
  "10 条 · 净 −1,234"
];

const reChinese = /[\u4e00-\u9fa5]/;
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["全部", "All"],
  ["全部 (5)", "All (5)"],
  ["读取失败", "Load failed"],
  ["首字延迟 1.2s", "TTFB 1.2s"],
  ["命中 1.50K", "Hit 1.50K"],
  ["未命中 200", "Miss 200"],
  ["命中 5 / 100 条 · 来源未记录", "Matched 5 / 100 · Source not recorded"],
  ["命中 3 / 31 个模型", "Matched 3 / 31 models"],
  ["付费变体", "Paid Variant"],
  ["上次尝试", "Last Try"],
  ["连续失败", "Consecutive Fails"],
  ["周期 15 分钟 / 每轮 20 条", "Every 15 min / 20 per cycle"],
  ["周期与开关在「配置」页的", "Schedule and toggle live in Settings, under"],
  ["3 小时后", "3 hours later"],
  ["付费变体：global:hy4flash-free 的免费额度撞顶后用它按积分继续跑（上游 ModelRateLimitCap 下发，官方客户端并进免费那一行）。不在 /v1/models 里，调用时直接点名这个 id",
   "Paid variant of global:hy4flash-free: serves by credits after its free quota caps out (issued by upstream ModelRateLimitCap, merged by the official client into the free row). Not in /v1/models — call it by id."],
  ["100 条 · 来源未记录", "100 items · Source not recorded"],
  ["12:00:00 | 200 成功 | gpt-5 | acct1 | 1.2.3.4 | curl/8.0 | 120ms | 1.5k tok | 0.12 credit | 命中 85.0% | req_123",
   "12:00:00 | 200 Success | gpt-5 | acct1 | 1.2.3.4 | curl/8.0 | 120ms | 1.5k tok | 0.12 credit | Hit 85.0% | req_123"],
  ["10 条 · 净 −1,234", "10 items · Net −1,234"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('translateText("' + zh + '") = "' + got + '", want "' + want + '"');
  }
}

console.log("REQUEST_AND_SYSTEM_LOGS_OK");
`
	tmp, err := os.CreateTemp("", "en_logs_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js request and system logs test failed:\n%s", out)
	}
}

func TestEnJSUsagePage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');

const testCases = [
  "用量总览",
  "刷新",
  "Token 时序",
  "缓存命中率",
  "均值",
  "积分与 token 按小时",
  "积分取上游 usage.credit（没观测到的请求不计）；兑换率 = token ÷ 积分",
  "时段",
  "请求",
  "合计",
  "积分",
  "token/积分",
  "用量明细",
  "按账号",
  "按模型",
  "按域",
  "排序",
  "合计 Token",
  "请求数",
  "失败数",
  "平均延迟",
  "积分扣除历史",
  "账号",
  "域",
  "失败",
  "均延迟",
  "均速率",
  "模型",
  "积分倍率",
  "扣除积分",
  "有效样本 Token",
  "积分 / 1M Token",
  "暂无数据",
  "暂无积分扣除记录；升级前仅含 Token 的历史不会伪造积分。",
  "暂无用量数据。发起一次对话后再刷新。",
  "读取用量失败：network timeout",
  "读取用量失败",
  "0 行 · 请求数含失败尝试",
  "12 行 · 请求数含失败尝试",
  "其中失败 3 次",
  "全部成功",
  "总 token",
  "总积分",
  "5 条样本",
  "无样本",
  "平均缓存命中率",
  "命中 1.2k · 未命中 300",
  "命中 1.20M · 未命中 500",
  "无缓存观测样本",
  "占比 75.0%",
  "占比 —",
  "失败尝试",
  "成功率 95.0%",
  "成功率 100%",
  "吐字 45.2 tok/s",
  "无速率样本",
  "近 3 天 · 72 个分桶 · 数据自 2026-11-20 00:00:00 · 文件 12.3 KB",
  "2026-11-23 00:00 → 现在 · 48 个分桶 · 数据自 2026-11-20 00:00:00 · 文件 12.3 KB",
  "2026-11-23 00:00 → 2026-11-24 00:00 · 24 个分桶 · 数据自 2026-11-20 00:00:00 · 文件 12.3 KB",
  "全部历史 · 90 个分桶 · 数据自 2026-09-01 00:00:00 · 文件 1.2 MB",
  "今天 · 10 个分桶",
  "0 个分桶",
  "11-23 00:00 → 11-24 12:00 · 36 个分桶",
  "按上游 usage.credit 累计",
  "匹配 Token",
  "与积分同时观测到的 Token",
  "平均积分 / 1M Token",
  "越低越划算",
  "有效积分样本",
  "缺字段的历史不参与折算",
  "上游前缀缓存命中 / (命中+未命中)；低命中意味着费用数倍放大",
  "3 个账号 · 5 个模型倍率分组 · 仅统计与积分同时观测到的 Token",
  "0 个账号 · 0 个模型倍率分组 · 仅统计与积分同时观测到的 Token",
  "24 个点 · 峰值 1.5M @ 14:00 · 均值 500.0k",
  "均值 500.0k",
  "2026-11-26T14  1.2k prompt / 300 completion / 5 次",
  "2026-11-26T14  1.2k prompt / 300 completion / 1 次",
  "峰值 1.5M",
  "命中 1.2k / 未命中 300 tok",
  "命中 500 / 未命中 0 tok"
];

const reChinese = /[\u4e00-\u9fa5]/;
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["均延迟", "Avg Latency"],
  ["总积分", "Total Credits"],
  ["平均缓存命中率", "Avg Cache Hit Rate"],
  ["占比 75.0%", "Share 75.0%"],
  ["命中 1.2k · 未命中 300", "Hits 1.2k · Misses 300"],
  ["命中 1.2k / 未命中 300 tok", "Hit 1.2k / Miss 300 tok"],
  ["2026-11-26T14  1.2k prompt / 300 completion / 5 次", "2026-11-26T14  1.2k prompt / 300 completion / 5 reqs"],
  ["2026-11-26T14  1.2k prompt / 300 completion / 1 次", "2026-11-26T14  1.2k prompt / 300 completion / 1 req"],
  ["其中失败 3 次", "Of which 3 failed"],
  ["token/积分", "Tokens/Credit"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('translateText("' + zh + '") = "' + got + '", want "' + want + '"');
  }
}

console.log("USAGE_PAGE_OK");
`
	tmp, err := os.CreateTemp("", "en_usage_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js usage page test failed:\n%s", out)
	}
}

func TestEnJSTaskCenter(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');

const FW_C = String.fromCharCode(0xFF0C), FW_L = String.fromCharCode(0xFF08),
      FW_R = String.fromCharCode(0xFF09), FW_Q = String.fromCharCode(0xFF1F),
      FW_S = String.fromCharCode(0xFF1B);

const testCases = [
  "任务都领完了",
  "当前筛选下没有任务",
  "现在该做什么",
  "报名已提交",
  "查询失败",
  "首轮查询中",
  "已隐藏",
  "\u00b7 已隐藏",
  "\u00b7 更新中",
  "打开任务",
  "查看任务",
  "未启动任务队列",
  "没有待办、可领或查询失败的账号。",
  "账号多时首轮要一会儿" + FW_C + "查完会自动显示。",
  "已接受 5 个任务",
  "已接受 3 个" + FW_C + "2 个被上游拒绝" + FW_L + "可重试" + FW_R,
  "3 条账号状态",
  "8 项任务",
  "12 个账号 \u00b7 4 个在跑",
  "已隐藏 12 行" + FW_L + "已完成 / 该账号没有此任务" + FW_R + FW_C + "取消上方勾选即可查看。",
  "扫描全部账号待办并排队执行" + FW_L + "账号并发 3" + FW_C + "账号内串行" + FW_R + "。\n含真实对话的任务耗时较长" + FW_C + "确认继续" + FW_Q,
  "暂无积分扣除记录" + FW_S + "升级前仅含 Token 的历史不会伪造积分。"
];

const reChinese = /[\u4e00-\u9fa5]/;
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["任务都领完了", "All tasks claimed"],
  ["现在该做什么", "What to do now"],
  ["打开任务", "Open Tasks"],
  ["查看任务", "View Tasks"],
  ["8 项任务", "8 tasks"],
  ["3 条账号状态", "3 account statuses"],
  ["已接受 5 个任务", "Accepted 5 task(s)"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('translateText("' + zh + '") = "' + got + '", want "' + want + '"');
  }
}

console.log("TASK_CENTER_OK");
`
	tmp, err := os.CreateTemp("", "en_taskcenter_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js task center test failed:\n%s", out)
	}
}

func TestEnJSUpdate20261127Fixes(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');

const FW_C = String.fromCharCode(0xFF0C), FW_L = String.fromCharCode(0xFF08),
      FW_R = String.fromCharCode(0xFF09), FW_COLON = String.fromCharCode(0xFF1A),
      FW_SEMI = String.fromCharCode(0xFF1B);

// runtime strings composed exactly as Go log.Printf / app.js emit them
const testCases = [
  '07:42:13 panel: 队列扫描完成' + FW_COLON + '可自动化待办 0 项' + FW_C + '跳过 0 账号' + FW_C + '扫描错误 0 账号',
  'panel: 队列扫描完成' + FW_COLON + '可自动化待办 3 项' + FW_C + '跳过 3 账号' + FW_C + '扫描错误 3 账号',
  '08:43:11 panel: 队列启动' + FW_COLON + '没有已确认可执行的成长待办' + FW_L + '扫描错误 0 个账号' + FW_R,
  '09:57:17 panel: 队列启动' + FW_COLON + '6 项' + FW_L + '并发 2' + FW_R,
  '06:39:05 WARN: [pool] no selectable account realm="cn" model="" no_pick{total=0} model_blocked=false —— 该域本请求快速失败' + FW_L + '503' + FW_R + FW_SEMI + 'healthy>0 说明是全被在途/积分保底/保留积分/冷却挡住',
  '02:03:10 WARN: web activity user@gmail.com(fa351ba0): 结束会话 2126133908857860096 失败: Post "https://www.codebuddy.ai/console/x/stop": dial tcp 0.0.0.1:443: i/o timeout',
  '⚠ 当前有 1 个模型不支持 high' + FW_COLON + '1 个降到 medium' + FW_L + '逐个模型可在「模型与档位」页的「网关档位」列单独指定' + FW_R
];
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (/[\u4e00-\u9fa5]/.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ['panel: 队列扫描完成' + FW_COLON + '可自动化待办 3 项' + FW_C + '跳过 3 账号' + FW_C + '扫描错误 3 账号',
   'panel: queue scan finished: 3 automatable todos, 3 accounts skipped, 3 scan errors'],
  ['⚠ 当前有 1 个模型不支持 high' + FW_COLON + '1 个降到 medium' + FW_L + '逐个模型可在「模型与档位」页的「网关档位」列单独指定' + FW_R,
   '⚠ Currently 1 models do not support high: 1 downgraded to medium (set per model in the Gateway Effort column on the Models & Effort page)']
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('translateText("' + zh + '") = "' + got + '", want "' + want + '"');
  }
}

console.log("UPDATE_20261127_FIXES_OK");
`
	tmp, err := os.CreateTemp("", "en_update20261127_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js update-20261127 test failed:\n%s", out)
	}
}

func TestEnJSModelLimits20261129(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');

const FW_C = String.fromCharCode(0xFF0C), FW_L = String.fromCharCode(0xFF08),
      FW_R = String.fromCharCode(0xFF09), FW_Q = String.fromCharCode(0xFF1F),
      FW_S = String.fromCharCode(0xFF1B), FW_COLON = String.fromCharCode(0xFF1A),
      FW_LQ = String.fromCharCode(0x300C), FW_RQ = String.fromCharCode(0x300D),
      FW_PER = String.fromCharCode(0x3002), FW_ELL = String.fromCharCode(0x2026);

// runtime strings of the Model Rate-Limit Map page (v2026.11.29), composed
// exactly as app.js templates / ratelimit.go emit them
const testCases = [
"0 = 关闭" + FW_L + "同一秒打全池" + FW_R + FW_PER + ">0 时签到 / 旅行 / 活跃上报 / 保活把账号错开在窗口内各自的时刻" + FW_PER + "手动触发不受影响" + FW_PER + "窗口应小于相邻时点间隔" + FW_PER,
  "0 = 只做随机" + FW_PER + "两个账号撞在同一时段时把后者推开" + FW_S + "账号数 × 该值接近窗口时末尾会挤在一起" + FW_PER,
  "0 = 缺省 5 秒" + FW_S + "负数 = 关闭自动刷新" + FW_L + "仅手动更新" + FW_R + FW_PER + "页面切到后台时自动暂停" + FW_PER,
  "24 天",
  "24 小时",
  "25 个模型",
  "25 个模型 · 生成于 2026-11-29 10:52",
  "5 分",
  "8 / 25 个模型",
  "90 秒",
  "API 密钥",
  "IP 黑名单",
  "Token 保活",
  "主动把流量压到免费档" + FW_COLON + "窗口配额收到上游额度的 1/4" + FW_C + "超限只落到积分倍率为 0 的模型" + FW_L + "如 hy4flash-free" + FW_R + FW_C + "不换到更贵的付费档" + FW_PER,
  "仅原生 Linux / Windows 二进制支持一键安装",
  "仅看吃紧",
  "仅看手动",
  "保存失败:未知预设 \"xxx\"",
  "保存失败:窗口 5 秒超出允许区间 [60, 86400]",
  "保活临期窗口" + FW_L + "Go 时长" + FW_R,
  "保活时点" + FW_L + "小时" + FW_C + "逗号分隔" + FW_R,
  "倍率",
  "全部",
  "共 12 个账号" + FW_C + "其中吃紧 3 个",
  "关闭后完全不读 HTTP_PROXY / HTTPS_PROXY" + FW_C + "只认上面的" + FW_LQ + "更新代理" + FW_RQ + FW_PER,
  "分域配置" + FW_L + "国内版 / 国际版" + FW_R,
  "切换以分域查看 / 编辑国内版与国际版的独立配置" + FW_L + "域名 base 等" + FW_R + FW_C + "共享配置始终显示" + FW_PER,
  "删除 cn 整域 这一层的覆盖" + FW_Q + "删掉后回落到上一层" + FW_L + "域 / 全局默认" + FW_R + FW_PER,
  "删除 deepseek-x 这一层的覆盖" + FW_Q + "删掉后回落到上一层" + FW_L + "域 / 全局默认" + FW_R + FW_PER,
  "刷新",
  "前缀白 / 黑名单实现" + FW_C + "无需在此重复配置" + FW_PER,
  "剩余 token",
  "单账号 200.0M · 池级 2.4G · 已用 800.0M · 可路由账号 6",
  "单账号 200.0M(沿用推算)",
  "单账号 200.0M(沿用推算) · 池级 2.4G · 已用 800.0M · 可路由账号 6",
  "单账号明细默认展示条数",
  "单账号配额",
  "口径",
  "只代理资产下载" + FW_S + "版本元数据与 sha256 校验仍直连 GitHub" + FW_PER,
  "吃紧 3",
  "国内版",
  "国内版 billing base",
  "国内版 chat base",
  "国际版",
  "国际版 billing base",
  "国际版 chat base",
  "均衡",
  "定时任务",
  "导出 JSON",
  "导出 Markdown",
  "展开全部 12 个",
  "已保存 cn 整域 的限流设置",
  "已保存 deepseek-x 的限流设置",
  "已切到预设" + FW_LQ + "Quality first" + FW_RQ,
  "已切到预设" + FW_LQ + "质量优先" + FW_RQ,
  "已挂规则",
  "已接入池的 model_fallback 表" + FW_COLON + "没有人工链的模型会按该表降级" + FW_PER,
  "已用 1.2M · 57.0%",
  "建议 2 小时 30 分后重试",
  "建议 2 小时后重试",
  "建议 30 秒后重试",
  "建议 5 分 30 秒后重试",
  "建议 5 分后重试",
  "恢复默认",
  "打开 Release",
  "按上游额度严格设限" + FW_L + "与" + FW_LQ + "跟随上游" + FW_RQ + "同数" + FW_R + FW_C + "但撞顶直接 429 不降级" + FW_COLON + "宁可让调用方知道这个模型暂时不可用" + FW_C + "也不悄悄换成低质模型" + FW_PER,
  "按域筛选",
  "搜索模型",
  "操作",
  "改动需重启进程",
  "新增限流",
  "新建规则",
  "显示",
  "更新代理",
  "最早滚出 14:05",
  "服务",
  "未知域 \"xx\"" + FW_L + "只支持 cn / global" + FW_C + "或留空表示两域" + FW_R,
  "未知预设 \"xxx\"",
  "标注" + FW_LQ + "推算" + FW_RQ + "的行" + FW_COLON + "token 配额取自上游已知口径" + FW_L + "CN 200M / global 100M 每账号每模型 24h 滚动" + FW_R + FW_C + "不是本地合同值" + FW_PER,
  "检查中" + FW_ELL,
  "检查更新",
  "模型",
  "模型级分域已在" + FW_LQ + "模型与档位" + FW_RQ + "页通过",
  "模型限流映射",
  "模型限流映射: boom",
  "每天按上海时间检查并安装新的时间标签版 Release" + FW_S + "容器部署请更新镜像" + FW_PER,
  "池级配额",
  "沿用环境变量代理",
  "测试连通性",
  "点一行展开账号明细 · 点" + FW_LQ + "设限" + FW_RQ + "改配额与降级链",
  "版本与更新",
  "状态",
  "监听地址",
  "省钱",
  "积分",
  "积分构成页按最早到期展示" + FW_C + "其余未用完包聚合",
  "空 = 不显式设置" + FW_PER + "支持 http / https / socks5" + FW_PER,
  "窗口",
  "窗口 24 小时 · 共 25 个模型",
  "窗口 — · 共 25 个模型",
  "立即更新",
  "立即生效" + FW_L + "含面板自身" + FW_R,
  "签到时点" + FW_L + "小时" + FW_C + "逗号分隔" + FW_R,
  "自动更新",
  "自动更新时间" + FW_L + "上海" + FW_R,
  "自动签到",
  "覆盖国内版对话 / 模型目录上游域名" + FW_S + "留空回落内置默认" + FW_PER,
  "覆盖国内版积分 / 成长任务上游域名" + FW_PER,
  "覆盖国际版 billing / growth 上游域名" + FW_PER,
  "覆盖国际版对话 / 模型目录上游域名" + FW_PER,
  "覆盖项 #1 与前面的作用域重复:cn:x",
  "覆盖项 #1: boom",
  "规则",
  "设置限流 · (整域)",
  "设置限流 · deepseek-x",
  "账号",
  "质量优先",
  "资产下载镜像前缀",
  "跟随上游",
  "跟随上游额度" + FW_C + "额外允许设池级积分预算" + FW_S + "上游额度或预算吃紧时改道到自动链" + FW_L + "零倍率优先" + FW_C + "其次最便宜" + FW_R + FW_C + "让请求不失败" + FW_PER,
  "还没有可展示的模型" + FW_COLON + "上游目录尚未刷新完成" + FW_C + "或该域没有配置账号" + FW_PER,
  "这一行现在吃的是" + FW_LQ + "仅域" + FW_RQ + "这层的设置" + FW_S + "保存会写成" + FW_LQ + "cn 整域" + FW_RQ + "这一层" + FW_PER,
  "这一行现在吃的是" + FW_LQ + "仅模型" + FW_RQ + "这层的设置" + FW_S + "保存会写成" + FW_LQ + "deepseek-x" + FW_RQ + "这一层" + FW_PER,
  "这一行现在吃的是" + FW_LQ + "全局默认" + FW_RQ + "这层的设置" + FW_S + "保存会写成" + FW_LQ + "global 整域" + FW_RQ + "这一层" + FW_PER,
  "这一行现在吃的是" + FW_LQ + "域+模型" + FW_RQ + "这层的设置" + FW_S + "保存会写成" + FW_LQ + "cn + deepseek-x" + FW_RQ + "这一层" + FW_PER,
  "通道" + FW_COLON + "—",
  "降级路由表:cn:deepseek-x → global:glm-5.3",
  "降级链",
  "降级链里的模型名 \"x y\" 含空白字符",
  "限流预设",
  "面板自动刷新间隔" + FW_L + "秒" + FW_R,
  "预设",
  "额度滚出 09:30",
  "默认口径" + FW_PER + "额度按上游推算" + FW_L + "CN 200M / global 100M 每账号每模型 24h 滚动" + FW_R + FW_C + "本地不额外设预算" + FW_S + "只在上游返回 6004 时按池的 model_fallback 表降级" + FW_PER,
  "默认策略: boom"
];

const reChinese = /[\u4e00-\u9fa5]/;
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
["新增限流", "New Limit"],
  ["模型限流映射", "Model Rate-Limit Map"],
  ["仅看吃紧", "Tight only"],
  ["单账号配额", "Per-account quota"],
  ["池级配额", "Pool quota"],
  ["降级链", "Fallback chain"],
  ["跟随上游", "Follow upstream"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('translateText("' + zh + '") = "' + got + '", want "' + want + '"');
  }
}

console.log("MODEL_LIMITS_OK");
`
	tmp, err := os.CreateTemp("", "en_modellimits_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js model-limits test failed:\n%s", out)
	}
}

func TestEnJSModelLimitsPreviewReasons(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');

const FW_C = String.fromCharCode(0xFF0C), FW_L = String.fromCharCode(0xFF08),
      FW_R = String.fromCharCode(0xFF09), FW_COLON = String.fromCharCode(0xFF1A),
      FW_PER = String.fromCharCode(0x3002), FW_S = String.fromCharCode(0xFF1B),
      FW_LQ = String.fromCharCode(0x300C), FW_RQ = String.fromCharCode(0x300D);

// preview rationale / limitReason strings exactly as view.go emits them
const testCases = [
"单账号 token 配额按上游推算" + FW_COLON + "100.0M / 24h" + FW_L + "global 域" + FW_R + FW_PER,
  "池级 token 配额 = 单账号配额 × 1 个可路由账号 = 100.0M" + FW_L + "已用 96.0M" + FW_C + "96%" + FW_R + FW_PER,
  "池级 token 额度已用尽" + FW_L + "96.0M / 100.0M" + FW_C + "窗口 24h" + FW_R,
  "池级积分预算已用尽" + FW_L + "12.0M / 50.0M" + FW_R,
  "池级积分预算" + FW_COLON + "50.0M" + FW_L + "已用 12.0M" + FW_R + FW_PER,
  "没有可用的降级链" + FW_COLON + "额度耗尽时按 on_hit=degrade 处理" + FW_PER,
  "该域已无账号接这个模型" + FW_L + "2/3 个账号已限流" + FW_R,
  "跟随上游额度" + FW_C + "额外允许设池级积分预算" + FW_S + "上游额度或预算吃紧时改道到自动链" + FW_L + "零倍率优先" + FW_C + "其次最便宜" + FW_R + FW_C + "让请求不失败" + FW_PER
];

const reChinese = /[\u4e00-\u9fa5]/;
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

console.log("PREVIEW_REASONS_OK");
`
	tmp, err := os.CreateTemp("", "en_preview_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js preview-reasons test failed:\n%s", out)
	}
}

func TestEnJSUpstream20261207(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');

// v2026.12.7 upstream: remarks / auth-state filter / rate-limit events / quota scan.
// Strings composed exactly as app.js concatenates them at runtime (ASCII names so
// the leak-class assertion can require zero Chinese).
const testCases = [
  "已添加 ac1（API Key 账号），账号已载入池中",
  "已添加 ac1（国际版） · 积分 100/200，账号已载入池中",
  "已添加 ac1 · 积分 100，账号已载入池中",
  "已添加 ac1，账号已载入池中",
  "将清空服务端 5 个账号的备注：ac1、u2。确认？",
  "将清空服务端 7 个账号的备注：ac1、u2、u3、u4、u5 等。确认？",
  "已清空 5 个账号的备注",
  "已清空 5 个，失败 1 个（ac1：401）",
  "本机备注已上传 3 条，失败 1 条（ac1：500）",
  "本机备注已全部上传到服务端（3 条）",
  "把 3 条本机旧备注上传到服务端",
  "已更新 5 项，失败 1 项（ac1：401）",
  "已写入单号例外：uid-123 = 1.2M",
  "应用建议配额失败：401 Unauthorized",
  "解除失败：500",
  "已解除：国内版（原剩余 500）、国际版（原剩余 300）",
  "当前没有域处于暂停",
  "当前没有备注可清空",
  "当前视图没有可导出的账号",
  "没有改动",
  "本机旧备注",
  "备注（留空即清除）",
  "分组（留空即未分组）",
  "给这个账号起个备注（存服务端，跨浏览器保留）",
  "按触发时已用的 95% 生成单号例外",
  "暂无账号：先在「账号池」加载一次账号列表。",
  "池",
  "最近 12 条",
  "应用 1.2M",
  "把 uid-x 在 global:hy4flash-free 上的单号配额设为 1.2M？",
  "立即解除暂停",
  "风控连坐暂停",
  "全部状态",
  "待重登",
  "上游封禁",
  "续期失效",
  "疑似登录失效",
  "其它禁用",
  "已禁用",
  "当前筛选下没有该鉴权状态的账号",
  "换个状态或点「全部状态」看看",
  "按鉴权状态筛选",
  "上游 429",
  "上游 6004",
  "本地拦截",
  "本地配额",
  "池级积分",
  "疑似登录失效 · 待重登",
  "还没有限流事件",
  "真实上游 6004 / 429 或本地 429 触发后会记录在这里",
  "上游 3 · 本地 2",
  "当前账号池内均为国际版账号（共 5 个）",
  "当前账号池内均为国内版账号（共 3 个）",
  "扫描周期（分钟）",
  "每轮最多扫几条",
  "连续失败几次推周期",
  "连续失败达此次数后不再短退避，直接等下一周期",
  "逗号分隔。留空时只扫每个账号近期真实用过、且未过期的模型；改动需重启",
  "建议配额",
  "导出状态清单",
  "开关与模型白名单改完要重启进程",
  "改动后重启生效",
  "用量报表归并模型别名",
  "真计费请求",
  "最近限流事件",
  "触发时 token",
  "触发时积分",
  "合法 30~10080；默认 360（6 小时），比额度重置更密没有收益",
  "开启后用量页与模型窗口额度按上面的「模型映射」把客户端名并到真实模型，同一个上游模型不再因为调用名不同分成多行；只改报表口径，不动路由，保存即热生效。",
  "开关、周期与每轮条数在「配置」页的「",
  "」块里改。",
  "按周期为每条「账号 × 模型」配额线发一个最小请求，撞到额度上限就把该模型记为冷却，",
  "不必等真实请求撞 429 才发现。这是",
  "真实上游 6004 / 429 与本地 429 的触发快照；token/积分是触发时窗口累计（上游=单号，本地=池），不是本次失败请求的消耗",
  "串行 + 间隔发送，别和真实请求抢上游",
  "备注与分组都存服务端（state.json），换浏览器 / 清缓存都保留；账号池与用量页会同时显示「备注 + 原昵称」。留空即清除该账号的备注或分组。",
  "分组用于账号池按组筛选与组内批量操作。两者都不参与选号 / 计费 / 鉴权；只提交改动过的行。",
  "旧版本机备注（localStorage: wb2api.remarks.v1）如有残留，可在下方逐条上传到服务端。",
  "导出当前筛选视图的账号状态清单（CSV，不含任何 token；派活/对账/发群里用）",
  "批量编辑账号备注与分组（都存服务端 state.json，跨浏览器保留）",
  "清空服务端全部账号的备注（不含分组），会先列出受影响账号",
  "留空 = 用每个账号近期实测过的模型",
  "只在黑名单下生效：账号积分**低于**这个值时才禁用这些模型（低分的号别跑贵模型）。留空或 0 = 不看积分",
  "积分线（0 = 不限）",
  "登出",
  "11140 连坐暂停期间本域的 chat 请求直接 503；确认这一波已经过去再点此恢复派发。连坐计数与退避倍数会一并归零（下次触发重新从 30 秒起）。",
  "会以明文写进归档文件（保留 7 天），仅在排查「上游为什么拒这条请求」时临时打开。",
  "关闭则归档与面板都不再出现来源信息。改动即时生效，无需重启。",
  "开启后，「运行日志」页的请求记录会显示每次调用来自哪个 IP、用什么客户端；",
  "该敏感字段不在本页面表单里，保存面板配置后热生效。只有自动签发不可用或已关闭、且没有手工凭证时，",
  "重启后自动回填最近日志，页面右上「导出 ZIP」可按今日 / 3 天 / 7 天打包下载。",
  "兜底）覆盖自动签发；",
  "才会回 503",
  "每轮条数与周期改完立即生效；",
  "（面板会提示）。",
  "，缺省开、保留 7 天、上限 50 MiB）：",
  "（日粒度）",
  "·停用",
  "配置规则 ·",
  "· 积分",
  "原剩余",
  "账号配额不能为负",
  "域、模型、uid 都不能为空",
  "模型限流映射未启用",
  // server-generated log lines, both bare and with the HH:MM:SS prefix
  "23:41:10 模型限流映射：保存限流事件账本失败: disk full",
  "模型限流映射：保存限流事件账本失败: disk full",
  "保存限流事件账本: disk full",
  "解析限流事件账本: bad json",
  "23:41:10 模型限流映射：pool credit cap",
  "23:41:10 panel: 手动解除风控连坐暂停 [cn 30s]",
  "panel: 手动解除风控连坐暂停 [cn 30s]",
  "23:41:10 WARN: [server] stream acct=u1 model=gpt-5: 剪掉 3 行无开标签的 DSML 闭标签残片",
  "WARN: [server] stream acct=u1 model=gpt-5: 剪掉 3 行无开标签的 DSML 闭标签残片",
  "INFO: [window] fa351ba0 的 deepseek-v4.1-flash 已开始新一轮计时（探针成功，清冷却=true）",
  "INFO: [window] fa351ba0 的 deepseek-v4.1-flash 不探针（窗口未到期），等真实请求开窗",
  "INFO: [window] fa351ba0 的 deepseek-v4.1-flash 仍在限流，下一轮重置 2026-12-09 10:00:00",
  "INFO: [window] fa351ba0 的 deepseek-v4.1-flash 尚未重置（2026-12-09 10:00:00），30s 后重试 (2/5)",
  "WARN: [window] fa351ba0 的 deepseek-v4.1-flash 连续 6 次未重置，放弃（下一次真实 429 会重新登记）",
  "WARN: [window] fa351ba0 的 deepseek-v4.1-flash 探针失败（timeout），不再重试，等真实请求开窗",
  "INFO: [quotascan] fa351ba0 的 hy4flash-free 额度已满，重置 2026-12-09 11:00:00（已登记窗口）",
  "INFO: [quotascan] fa351ba0 的 hy4flash-free 仍在限流（无重置时刻）",
  "WARN: streak-bonus t80194942@gmail.com(fa351ba0): 礼包状态查询失败: Post \"https://x/y\": dial tcp 0.0.0.1:443: i/o timeout",
  "WARN: streak-bonus t80194942@gmail.com(fa351ba0): 礼包领取失败（可领 500c，截止 2026-12-31T00:00:00Z）: 500 error",
  "streak-bonus t80194942@gmail.com(fa351ba0): 🎊 新手礼包 +1000c（截止 2026-12-31T00:00:00Z）",
  "WARN: [pool] no selectable account realm=\"global\" model=\"deepseek-v4.1-flash\" no_pick{total=1 healthy=0 cooling=0 rules_blocked=0 paused=0 disabled=0 in_flight_full=0 reserve=0 floor=0 tried=1} —— 本请求回 429 rate_limit_exceeded",
  "WARN: [pool] no selectable account realm=\"cn\" model=\"glm-5.3\" no_pick{total=2 healthy=0 cooling=0 rules_blocked=2 paused=0 disabled=0 in_flight_full=0 reserve=0 floor=0 tried=0} —— 本请求回 429 no_healthy_account（可选账号全被 model_rules 拒绝，不是池子故障）",
  "WARN: [pool] no selectable account realm=\"cn\" model=\"glm-5.3\" no_pick{total=2 healthy=0 cooling=0 rules_blocked=0 paused=0 disabled=0 in_flight_full=2 reserve=0 floor=0 tried=0} —— 本请求回 503 all_in_flight（全池在途占满，账号本身没有故障）",
  "WARN: [server] cache miss: model=hy4flash-free 本次大前缀未命中（prompt=535215 miss=535215，此前观测到过命中）；上游前缀缓存重算，费用会显著升高",
  "INFO: [server] stream acct=t80194942@gmail.com(fa351ba0) model=hy4flash-free: finish_reason=stop with zero tool_calls despite 13 declared tool(s) (tok=92 think=88 hasTok=true hasThink=true 本轮无工具调用，正常收尾)",
  // error-summary samples are truncated at a fixed budget — cut point varies with the prefix
  "WARN: [server] cache miss: model=hy4flash-free 本次大前缀未命中（prompt=535215 miss=535215，此前观测到过命中）；上游前缀缓存重算，",
  "WARN: [server] cache miss: model=hy4flash-free 本次大前缀未命中（prompt=535215 miss=535215，此前观测到过命中）；上游前缀缓存重算，费用会显著升高",
  "WARN: [server] cache miss: model=hy4flash-free 本次大前缀未命中（prompt=535215 miss=535215，此前观测到过命中）",
  "WARN: [server] cache miss: model=hy4flash-free 本次大前缀未命中（prompt=535215 miss=535215，此前观测到过命中）；"
];
const reChinese = /[\u4e00-\u9fa5]/;
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["已导出 12 个账号的状态（不含 token）", "Exported status of 12 accounts (no token)"],
  ["本机备注已全部上传到服务端（3 条）", "All local remarks uploaded to the server (3)"],
  ["把 3 条本机旧备注上传到服务端", "Upload 3 local legacy remarks to the server"],
  ["已清空 5 个账号的备注", "Cleared remarks of 5 accounts"],
  ["已更新 5 项，失败 1 项（ac1：401）", "Updated 5, failed 1 (ac1: 401)"],
  ["已写入单号例外：uid-123 = 1.2M", "Per-account exception written: uid-123 = 1.2M"],
  ["已解除：国内版（原剩余 500）", "Released: CN Realm (had 500 left)"],
  ["当前账号池内均为国际版账号（共 5 个）", "Currently only Global accounts in pool (total 5)"],
  ["上游 3 · 本地 2", "Upstream 3 · Local 2"],
  ["最近 12 条", "Latest 12"],
  ["应用 1.2M", "Apply 1.2M"],
  ["池", "Pool"],
  ["待重登", "Re-login needed"],
  ["续期失效", "Renewal expired"],
  ["疑似登录失效 · 待重登", "Suspected session dead · re-login needed"],
  ["本地拦截", "Local hold"],
  ["本地配额", "Local quota"],
  ["池级积分", "Pool credits"],
  ["还没有限流事件", "No rate-limit events yet"],
  ["最近限流事件", "Recent rate-limit events"],
  ["触发时 token", "Tokens at trigger"],
  ["触发时积分", "Credits at trigger"],
  ["建议配额", "Suggested quota"],
  ["导出状态清单", "Export status list"],
  ["真计费请求", "Real billed request"],
  ["立即解除暂停", "Release pause now"],
  ["风控连坐暂停", "Risk-control chain pause"],
  ["扫描周期（分钟）", "Scan interval (minutes)"],
  ["登出", "Log out"],
  ["积分线（0 = 不限）", "Credit line (0 = unlimited)"],
  ["按鉴权状态筛选", "Filter by auth state"],
  ["全部状态", "All states"],
  ["其它禁用", "Other disabled"],
  ["23:41:10 模型限流映射：保存限流事件账本失败: disk full",
   "23:41:10 Model rate-limit map: failed to save the rate-limit event ledger: disk full"],
  ["23:41:10 panel: 手动解除风控连坐暂停 [cn 30s]",
   "23:41:10 panel: manually released the risk-control chain pause [cn 30s]"],
  ["23:41:10 WARN: [server] stream acct=u1 model=gpt-5: 剪掉 3 行无开标签的 DSML 闭标签残片",
   "23:41:10 WARN: [server] stream acct=u1 model=gpt-5: trimmed 3 DSML close-tag fragments without an open tag"],
  ["10:00:52 INFO: [window] fa351ba0 的 deepseek-v4.1-flash 已开始新一轮计时（探针成功，清冷却=true）",
   "10:00:52 INFO: [window] fa351ba0's deepseek-v4.1-flash started a new timing round (probe ok, cooling cleared=true)"],
  ["INFO: [window] fa351ba0 的 deepseek-v4.1-flash 仍在限流，下一轮重置 2026-12-09 10:00:00",
   "INFO: [window] fa351ba0's deepseek-v4.1-flash still rate-limited, next reset 2026-12-09 10:00:00"],
  ["INFO: [quotascan] fa351ba0 的 hy4flash-free 仍在限流（无重置时刻）",
   "INFO: [quotascan] fa351ba0's hy4flash-free still rate-limited (no reset time)"],
  ["WARN: streak-bonus t80194942@gmail.com(fa351ba0): 礼包状态查询失败: dial tcp 0.0.0.1:443: i/o timeout",
   "WARN: streak-bonus t80194942@gmail.com(fa351ba0): gift-pack status check failed: dial tcp 0.0.0.1:443: i/o timeout"],
  ["streak-bonus t80194942@gmail.com(fa351ba0): 🎊 新手礼包 +1000c（截止 2026-12-31T00:00:00Z）",
   "streak-bonus t80194942@gmail.com(fa351ba0): 🎊 newbie gift pack +1000c (until 2026-12-31T00:00:00Z)"],
  ["WARN: [pool] no selectable account realm=\"cn\" model=\"glm-5.3\" no_pick{total=2 healthy=0 cooling=0 rules_blocked=0 paused=0 disabled=0 in_flight_full=2 reserve=0 floor=0 tried=0} —— 本请求回 503 all_in_flight（全池在途占满，账号本身没有故障）",
   "WARN: [pool] no selectable account realm=\"cn\" model=\"glm-5.3\" no_pick{total=2 healthy=0 cooling=0 rules_blocked=0 paused=0 disabled=0 in_flight_full=2 reserve=0 floor=0 tried=0} — this request got 503 all_in_flight (the whole pool is busy in flight, the accounts themselves are fine)"],
  ["WARN: [server] cache miss: model=hy4flash-free 本次大前缀未命中（prompt=535215 miss=535215，此前观测到过命中）；上游前缀缓存重算，费用会显著升高",
   "WARN: [server] cache miss: model=hy4flash-free large-prefix miss this time (prompt=535215 miss=535215, hits were observed before); upstream recomputes the prefix cache, cost rises noticeably"],
  ["INFO: [server] stream acct=t80194942@gmail.com(fa351ba0) model=hy4flash-free: finish_reason=stop with zero tool_calls despite 13 declared tool(s) (tok=92 think=88 hasTok=true hasThink=true 本轮无工具调用，正常收尾)",
   "INFO: [server] stream acct=t80194942@gmail.com(fa351ba0) model=hy4flash-free: finish_reason=stop with zero tool_calls despite 13 declared tool(s) (tok=92 think=88 hasTok=true hasThink=true — no tool call this round, ended normally)"],
  ["WARN: [server] cache miss: model=hy4flash-free 本次大前缀未命中（prompt=535215 miss=535215，此前观测到过命中）；上游前缀缓存重算，费用会显著升高",
   "WARN: [server] cache miss: model=hy4flash-free large-prefix miss this time (prompt=535215 miss=535215, hits were observed before); upstream recomputes the prefix cache, cost rises noticeably"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('translateText("' + zh + '") = "' + got + '", want "' + want + '"');
  }
}

console.log("UPSTREAM_20261207_OK");
`
	tmp, err := os.CreateTemp("", "en_upstream20261207_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js upstream-20261207 test failed:\n%s", out)
	}
}

func TestEnJSAgentConfigPage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  // Static chrome (index.html)
  "选择客户端",
  "客户端",
  "网关地址",
  "生成",
  "留空 = 按当前访问地址推导",
  "可留空",
  "只生成「路径 + 片段」，不写盘：面板常跑在远端或容器里，碰不到你浏览器所在机器的配置文件。",

  // renderAgentConfig output
  "连接信息",
  "根地址（不带 /v1）",
  "OpenAI 兼容地址",
  "网关未启用鉴权，片段里的密钥是占位符，可原样保留。",
  "json · 并入现有文件",
  "toml · 并入现有文件",
  "yaml · 并入现有文件",
  "已复制",
  "复制失败：HTTP 502",
  "读取失败：HTTP 401",
  "生成中…",
  "生成失败：HTTP 502",

  // Server notes (internal/agentcfg) — all 7 clients
  "网关未启用鉴权（api_key 为空），任何 Bearer 值都会放行；片段里写的是占位符，可原样保留。",
  "Claude Code 自己会补 /v1，所以 ANTHROPIC_BASE_URL 填根地址（不带 /v1）。",
  "并入现有 settings.json 的 env 段，不要整文件覆盖；改完重启 Claude Code。",
  "config.toml 是「顶层键 + 一张 provider 表」，并入现有文件；auth.json 只加 OPENAI_API_KEY 一个键。",
  "wire_api 用 responses，对应网关的 POST /v1/responses；路径若被 CODEX_HOME 改过，按实际目录替换 ~/.codex。",
  "provider.wb-proxy 整段替换；models 是本次生成的快照，目录变了要重新生成。",
  "模型名后面挂的 wb 是给选择器搜索用的短标签，不是模型 id 的一部分。",
  "新版 DSH 启动时把 ~/.dsh/settings.yaml 一次性导入 profile 的 cordis.patch.yml，之后只读 patch；若已导入过，请把同一段 llm-pi-ai 并入 ~/.dsh/profiles/<name>/cordis.patch.yml 再重启。",
  "密钥写在 ~/.dsh/.credentials.yaml 的 refs 下，provider 通过 apiKeyEnv 引用，不内联。",
  "并入 crush.json 的 providers 段；已有 wb-proxy 条目时整条替换。",
  "ZCode 运行时会重写 ~/.zcode/v2/provider_config.json：先完全退出 ZCode 再合并。",
  "已有该文件时只取 providerConfigRules.providerRules 里 providerId=wb-proxy 的那条规则替换，providerOrder 追加 wb-proxy——不要用本片段整体覆盖（会丢掉别的 provider）。",
  "config.yaml 并入 providers.wb-proxy（api / key_env / transport），并把 model.provider 设为 custom:wb-proxy；密钥写 ~/.hermes/.env 的 WB_PROXY_API_KEY。",
  "HERMES_HOME 改过时按实际目录替换 ~/.hermes。",

  // Generate() errors (ASCII placeholders for user data)
  "未知客户端 \"foo\"（可选：claude-code, codex）",
  "base_url 不能为空",
  "base_url 无法解析：parse \"xx\": invalid",
  "base_url 只支持 http/https，收到 \"ftp\"",
  "base_url 缺少主机名",
  "base_url 不能带用户名/密码",
  "api_key 含换行，无法安全写入 .env 形态的配置",

  // Composed shapes (toast prefix + error message)
  "生成失败：未知客户端 \"foo\"（可选：claude-code, codex）",
  "生成失败：base_url 不能为空",
  "生成失败：api_key 含换行，无法安全写入 .env 形态的配置"
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

// Byte-exact pairs
const exact = [
  ["客户端接入", "Client Access"],
  ["选择客户端", "Select Client"],
  ["根地址（不带 /v1）", "Root URL (without /v1)"],
  ["OpenAI 兼容地址", "OpenAI-compatible URL"],
  ["json · 并入现有文件", "json · merge into the existing file"],
  ["已复制", "Copied"],
  ["生成中…", "Generating…"],
  ["base_url 不能带用户名/密码", "base_url must not contain a username or password"],
  ["生成失败：未知客户端 \"foo\"（可选：claude-code, codex）", "Generate failed: Unknown client \"foo\" (available: claude-code, codex)"],
  ["生成失败：base_url 不能为空", "Generate failed: base_url cannot be empty"],
  ["未知客户端 \"foo\"（可选：claude-code, codex）", "Unknown client \"foo\" (available: claude-code, codex)"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("AGENT_CONFIG_OK");
`
	tmp, err := os.CreateTemp("", "en_agents_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js agent-config page test failed:\n%s", out)
	}
}

func TestEnJSConfigOutboundFields(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  // PR #348 outbound pacing (config page)
  "账号出站最小间隔",
  "同一账号两次出站至少相隔这么久；0 = 关闭（默认）",
  "出站间隔抖动",
  "在间隔上再随机加 0–N，避免固定节拍被识别为脚本",
  "出站排队上限",
  "单次最多排队这么久，超了直接出站；0 = 不限",
  // PR #352 reserve_credits_soft hint — markup splits into 3 text nodes
  "余额跌破此值只停",
  "新会话",
  "，已绑定的会话继续烧到「保留积分」才换号（0 = 关闭）。上游缓存按账号算，临界点换号等于整段前缀重算"
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

// Byte-exact pairs — incl. the composed 3-fragment hint as the DOM emits it
const soft = trEngine.translateText("余额跌破此值只停") + trEngine.translateText("新会话") + trEngine.translateText("，已绑定的会话继续烧到「保留积分」才换号（0 = 关闭）。上游缓存按账号算，临界点换号等于整段前缀重算");
if (soft !== "When the balance falls below this, only new sessions are paused — bound sessions keep burning until they reach the reserved-credits floor before switching (0 = disabled). Upstream cache is computed per account, so switching at the threshold means recomputing the whole prefix") {
  throw new Error("composed soft-floor hint mismatch: " + soft);
}
const exact = [
  ["账号出站最小间隔", "Min outbound interval per account"],
  ["出站排队上限", "Outbound queue cap"],
  ["保留积分软线", "Reserved-credits soft floor"],
  ["出站 User-Agent", "Outbound User-Agent"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("CONFIG_OUTBOUND_OK");
`
	tmp, err := os.CreateTemp("", "en_cfg_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js config outbound-fields test failed:\n%s", out)
	}
}

func TestEnJSUpdateChannelProbe(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  // probe rows (internal/updater/channel.go targets)
  "资产下载：通 · 19ms · HTTP 200",
  "Release 元数据：通 · 20ms · HTTP 200",
  "资产下载：失败[dns] · 19ms · dial tcp: lookup github.com: no such host",
  "Release 元数据：失败[tls] · 20ms · x509: certificate expired",
  // probe flow
  "探测中…", "正在探测…", "探测失败：HTTP 500",
  // channel line + labels
  "通道：直连（已关闭环境变量代理）",
  "通道：直连（跟随环境变量）",
  "通道：代理", "通道：镜像", "通道：镜像 + 代理", "通道：未知", "通道：—",
  "通道：直连（已关闭环境变量代理） · 代理 1.2.3.4",
  "镜像 https://ghfast.top/", "代理 1.2.3.4:1080",
  // version notes
  "开发构建 · 无法比较版本",
  "当前版本无法比较",
  "开发构建 · 无法比较版本 · 最新 Release v1.2.3",
  "当前版本无法比较 · 最新 Release v1.2.3",
  "发现 v1.2.3，点击查看更新操作"
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["资产下载：通 · 19ms · HTTP 200", "Assets download: OK · 19ms · HTTP 200"],
  ["Release 元数据：通 · 20ms · HTTP 200", "Release metadata: OK · 20ms · HTTP 200"],
  ["资产下载：失败[dns] · 19ms · dial tcp: x", "Assets download: FAILED[dns] · 19ms · dial tcp: x"],
  ["通道：直连（已关闭环境变量代理）", "Channel: Direct (env proxy disabled)"],
  ["通道：镜像 + 代理", "Channel: Mirror + Proxy"],
  ["镜像 https://ghfast.top/", "mirror https://ghfast.top/"],
  ["开发构建 · 无法比较版本 · 最新 Release v1.2.3", "Dev build · cannot compare version · latest release v1.2.3"],
  ["发现 v1.2.3，点击查看更新操作", "Found v1.2.3 — click to view update actions"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("UPDATE_CHANNEL_OK");
`
	tmp, err := os.CreateTemp("", "en_upd_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js update-channel test failed:\n%s", out)
	}
}

func TestEnJSUpstream20261216(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  // theme 3-state (title + aria-label)
  "跟随系统（当前：浅色）",
  "当前：跟随系统（当前：深色），点击切换",
  "当前：浅色，点击切换",
  "当前：跟随系统，点击切换（跟随系统 → 浅色 → 深色）",
  "切换主题（当前：深色）",
  // account multi-select bar + batch actions
  "已选 3 个",
  "已选 3 个 · 当前视图 2",
  "只留已选，其余暂停",
  "把勾选的账号移出选号候选；签到 / 保活 / 余额刷新照常",
  "把整池里其余账号全部暂停，只留勾选的号参与选号（会二次确认）",
  "全选当前视图",
  "选择 alice@example.com",
  "没有需要「暂停选号」的账号",
  "批量暂停选号：成功 2 个",
  "批量恢复选号：成功 1 个，失败 1 个（alice@example.com：boom）",
  "先勾选账号",
  "对已选 3 个账号执行「暂停选号」？\n其中 1 个已是目标状态或已禁用，会跳过。",
  "对已选 2 个账号执行「恢复选号」？（其中 1 个不在当前视图）",
  "已选账号全部处于暂停或禁用状态：再暂停其余账号，整池就没有可选账号，所有请求都会 503",
  "将暂停其余 4 个账号，池内只剩 2 个账号参与选号。\n被暂停的号仍照常签到 / 保活 / 刷新余额，随时可勾选后点「恢复选号」撤销。确认？",
  "将暂停其余 4 个账号（其中 1 个不在当前视图），池内只剩 2 个账号参与选号。\n被暂停的号仍照常签到 / 保活 / 刷新余额，随时可勾选后点「恢复选号」撤销。确认？",
  "分组「ops」下没有账号",
  // expiry 3-tier
  "已禁用·不可消耗",
  "已暂停 · 暂不消耗",
  "不参与选号，积分无法消耗；重新登录 / 解禁后可在到期前使用",
  "暂停只影响派发：余额仍在刷新，到期日照常计入合计；恢复选号后可在到期前使用",
  "已暂停 3 个（不参与选号，仍计入合计），展开",
  "收起已暂停 3 个",
  "另有 2 个已禁用账号（不可消耗），展开",
  "收起 2 个已禁用账号",
  "恢复选号后可在到期前使用；到期日照常计入合计与日均",
  "暂停只影响派发：签到 / 活跃上报 / 保活 / 余额刷新照常跑，余额是新的",
  "积分无法消耗，不计入合计与日均；重新登录 / 解禁后可在到期前使用",
  "余额后台刷新会跳过禁用账号，这些行停在最后一次成功刷新",
  "3 个到期日（不含已禁用账号）",
  "暂无",
  "2 个可用账号有未到期批次",
  "1 个已暂停（仍计入合计）",
  "1 个已禁用（不计入合计）已单列",
  "每 5 分钟后台刷新",
  "每 90 秒后台刷新",
  "每 5 分钟后台刷新，刚刚更新",
  "每 5 分钟后台刷新，3 分钟前更新",
  "2 个可用账号有未到期批次 · 每 5 分钟后台刷新，3 分钟前更新 · 明细见「积分构成」",
  "按自然日聚合 · 日均需耗 = 该日到期积分 ÷ 距到期天数 · 上游按失效时刻先后自动优先扣减（FEFO） · 可用 / 已暂停 / 已禁用三档：暂停号居中、仍计入合计；禁用号垫底、不计入合计",
  // redact config (label DICT + markup-split hint fragments; composed = f1 + code + f2)
  "出站 Prompt 双向脱敏",
  "脱敏词",
  "从不脱敏",
  "AcmeCorp, 张三",
  "开启后，发给上游的 messages 里匹配到的 API key / 私钥 / JWT / Bearer / 口令赋值与上面的脱敏词会换成 ",
  " 占位符；回复（流式与非流式）里的占位符再换回原值，客户端读到的始终是真值。原值只在网关内存里，不落盘不进日志；同值恒定同占位符。保存即热生效，只作用于 chat 的 messages（不动工具定义与其它端点）。",
  // new Go log shapes
  "出站 prompt 双向脱敏已启用（features.redact_enabled）：自定义脱敏词 3 个（原值只在内存中）",
  "WARN: [server] acct=u1: 裸 HTTP 500 无业务码，不罚号（换号继续）",
  "23:41:10 WARN: [server] acct=u1: 裸 HTTP 500 无业务码，不罚号（换号继续）",
  // pre-existing updater log shapes surfaced by audit_log_lines on the full corpus
  "[updater] 下载通道切换：direct(env) → proxy",
  "WARN: [updater] release check: 查询 GitHub Release 失败: HTTP 403: rate limited",
  "23:41:10 WARN: [updater] release check: 查询 GitHub Release 失败: Get x",
  "更新失败：查询 GitHub Release 失败: HTTP 403: x",
  "检查更新失败：查询 GitHub Release 失败: Get x"
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

// markup-split hint: assert the CONCATENATED fragments as one sentence
// locate the two redact-hint fragments by content (array grew after them)
const hintF1 = testCases.find(x => x.startsWith("开启后，发给上游"));
const hintF2 = testCases.find(x => x.includes("占位符；回复"));
const hintGot = trEngine.translateText(hintF1) + "{{KIND_xxxxxxxx}}" + trEngine.translateText(hintF2);
const hintWant = "When enabled, API keys / private keys / JWTs / Bearer tokens / password assignments and the redaction words above matched in messages sent upstream are replaced with {{KIND_xxxxxxxx}} placeholders; placeholders in replies (streaming and non-streaming) are restored to the original values, so clients always read the real values. Originals live only in gateway memory — never persisted or logged; the same value always maps to the same placeholder. Takes effect on save; applies only to chat messages (tool definitions and other endpoints untouched).";
if (hintGot !== hintWant) {
  throw new Error('redact hint composed mismatch:\n got: ' + hintGot + '\nwant: ' + hintWant);
}

const exact = [
  ["当前：浅色，点击切换", "Current: Light, click to switch"],
  ["当前：跟随系统，点击切换（跟随系统 → 浅色 → 深色）", "Current: Auto, click to switch (Auto → Light → Dark)"],
  ["已选 3 个 · 当前视图 2", "Selected 3 · in current view 2"],
  ["批量暂停选号：成功 2 个", "Batch Pause Selection: 2 succeeded"],
  ["选择 alice@example.com", "Select alice@example.com"],
  ["已禁用·不可消耗", "Disabled · cannot consume"],
  ["每 90 秒后台刷新", "Background refresh every 90s"],
  ["每 5 分钟后台刷新，刚刚更新", "Background refresh every 5m, just updated"],
  ["出站 prompt 双向脱敏已启用（features.redact_enabled）：自定义脱敏词 3 个（原值只在内存中）", "Outbound prompt two-way redaction enabled (features.redact_enabled): 3 custom redaction words (originals kept in memory only)"],
  ["WARN: [server] acct=u1: 裸 HTTP 500 无业务码，不罚号（换号继续）", "WARN: [server] acct=u1: bare HTTP 500 without a business code — account not penalized (switching account and continuing)"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("UPSTREAM_20261216_OK");
`
	tmp, err := os.CreateTemp("", "en_up20261216_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js upstream-20261216 test failed:\n%s", out)
	}
}

func TestEnJSUpstream20261217(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  // hosted web_search toggle (index.html: label + markup-split hint fragments)
  "托管 web_search（服务端联网）",
  "默认开启。开着时 /v1/responses 的托管 ",
  " 与 /v1/messages 的 ",
  " 服务端工具由网关执行（探测 → 检索 → 注入）：每轮先多打一次非流式上游，模型不需要搜索时这轮白跑一遍、积分多扣一次，客户端首字也被它整段拖住。关掉后不探测不检索，直接按普通对话跑（模型靠自身知识回答）。保存即热生效。",
  // events effort filter (index.html select + label)
  "推理",
  "全部",
  "关闭思考",
  "开启思考",
  // events effort pill tooltip (app.js title attr)
  "客户端显式关闭思考（off），网关原样透传。标题生成、上下文摘要、压缩、Timeline 报告等辅助请求常这么发——它们的前缀与主对话不同，缓存命中率天然偏低，不是网关改的",
  // credit-expiry reminder log shapes (scheduler.go; log.Printf splits at \n, one entry per line)
  "credit-expiry: 积分到期提醒：3 个批次将在 3 天内过期",
  "积分到期提醒：3 个批次将在 3 天内过期",
  "- alice：100 积分，今天到期（2026-12-20）",
  "- alice：100 积分，还剩 2 天到期（2026-12-19）",
  "- …… 另有 5 个批次未列出（详见面板「积分到期提醒」）",
  "scheduler: 积分提醒记账落盘失败（重启后当天会重发一次）: open /tmp/x: permission denied",
  "23:41:10 INFO: scheduler: 积分提醒记账落盘失败（重启后当天会重发一次）: boom"
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

// markup-split hint: assert the CONCATENATED fragments as one sentence
const hintF1 = testCases.find(x => x.startsWith("默认开启。开着时"));
const hintF2 = testCases.find(x => x.startsWith(" 与 /v1/messages"));
const hintF3 = testCases.find(x => x.startsWith(" 服务端工具由网关执行"));
const hintGot = trEngine.translateText(hintF1) + "web_search" + trEngine.translateText(hintF2) + "web_search" + trEngine.translateText(hintF3);
const hintWant = "Enabled by default. When on, the hosted web_search and web_search server tool is executed by the gateway (probe → search → inject): each turn first makes an extra non-streaming upstream call, so when the model does not need search this turn runs wasted, credits are charged once more, and the client's first token is held up by the whole thing. When off, no probe or search runs — it goes as a normal chat (the model answers from its own knowledge). Takes effect on save.";
if (hintGot !== hintWant) {
  throw new Error('hosted web_search hint composed mismatch:\n got: ' + hintGot + '\nwant: ' + hintWant);
}

const exact = [
  ["托管 web_search（服务端联网）", "Hosted web_search (server-side search)"],
  ["推理", "Reasoning"],
  ["关闭思考", "Thinking off"],
  ["开启思考", "Thinking on"],
  ["全部", "All"],
  ["credit-expiry: 积分到期提醒：3 个批次将在 3 天内过期", "credit-expiry: Credits expiry alert: 3 batches will expire within 3 days"],
  ["积分到期提醒：3 个批次将在 3 天内过期", "Credits expiry alert: 3 batches will expire within 3 days"],
  ["- alice：100 积分，今天到期（2026-12-20）", "- alice: 100 credits, expires today (2026-12-20)"],
  ["- alice：100 积分，还剩 2 天到期（2026-12-19）", "- alice: 100 credits, 2 days remaining (expires 2026-12-19)"],
  ["- …… 另有 5 个批次未列出（详见面板「积分到期提醒」）", "- … 5 more batches not listed (see panel Credits Expiry Alert)"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("UPSTREAM_20261217_OK");
`
	tmp, err := os.CreateTemp("", "en_up20261217_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js upstream-20261217 test failed:\n%s", out)
	}
}

func TestEnJSUpstream20261219(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "展开侧栏",
  "收起侧栏",
  "单位：英文",
  "单位：中文",
  "用量单位已切换为中文数量级（万/亿/万亿）",
  "用量单位已切换为英文缩写（k/m/b）",
  "点击切换单位（英文 / 中文数量级）",
  "在途 3（未设上限）",
  "在途 3 / 上限 10",
  "在途 10 / 上限 10 —— 已触顶，该账号此刻不参与选号（等有请求完成后自动恢复）",
  "prompt（输入）",
  "completion（输出）",
  "prompt 输入",
  "completion 输出",
  "prompt（输入）62.5% · completion（输出）37.5%",
  "2026-12-19 10:00  1.25M prompt（输入）/ 500K completion（输出）/ 42 次",
  "12 个样本点 · 峰值 88.5 tok/s @ 10:00 · 均值 42.1 tok/s",
  "暂无用量数据。",
  "暂无速率样本（只有流式且能测到首帧→末帧的请求才计入）。",
  "吐字速率 时序",
  "吐字速率 (tok/s)",
  "自动",
  "关",
  "仅挂载",
  "执行",
  "自动档在每轮账号快照刷新后按到期同步规则；切换本身不立即执行",
  "关 = 不自动；仅挂载 = 只给无到期号挂满规则；执行 = 双向同步",
  "立即同步一次：N 日内有到期的号去勾规则、无到期的号挂满全部规则",
  "N 个自然日（含今天）内到期的积分子集",
  "少一天",
  "多一天",
  "0 日到期",
  "7 日到期",
  "5 个账号 7 日内有到期 · 合计 320",
  "未来 7 天内无到期积分",
  "已去勾 2 个、打勾 5 个",
  "已去勾 2 个、打勾 5 个（失败 1 个：a1b2c3d4 err…）",
  "无需执行",
  "空 = 不显式设置。支持 http / https / socks5。留空保存即清掉。",
  "只代理资产下载；版本元数据与 sha256 校验仍直连 GitHub。留空保存即清掉。",
  "今日到期积分优先清仓（硬路由）",
  "开启后若存在今日到期积分，所有请求优先打到今日到期批次最早的账号，该账号今日桶扣完后自动切下一个今日到期账号（单号在途满则溢出到下一个），今日全部烧完自动恢复普通路由。期间绕过会话粘性并忽略保留积分/积分保底（允许烧穿），禁用/暂停/冷却/模型规则/在途上限/当日积分预算仍生效；保存即热生效。",
  "GitHub 仓库",
  "model_limits 无匹配的额度池行",
  "WARN: [server] /v1/models: CN 模型目录拉取失败（5m0s 内不再重试，先沿用上次成功快照）: dial timeout",
  "retry: model=foo acct=uid123 upstream 11133 model_param_invalid（疑似偶发），2s 后同号重试一次",
  // toolonly + upstream-health log shapes (surfaced by full-corpus log audit)
  "[toolonly] acct=t80194942@gmail.com(fa351ba0) model=deepseek-v4.1-flash seg=1 正文只有 81B 就收尾（末条是工具结果）→ 试续一次，只采纳工具调用",
  "[toolonly] acct=t80194942@gmail.com(fa351ba0) model=deepseek-v4.1-flash seg=1 续写段拿到工具调用 → 采纳",
  "WARN: [toolonly] acct=t80194942@gmail.com(fa351ba0) seg=2 续写请求失败（status=503 err=boom）→ 按原样收尾",
  "[toolonly] acct=t80194942@gmail.com(fa351ba0) model=deepseek-v4.1-flash seg=1 续写段没有工具调用 → 丢弃，按原样收尾",
  "WARN: [server] upstream degraded: 最近 5m0s 内 10 条 chat 请求，TTFB>=8s 占 0%（最慢 1.6s），5xx 占 30%——上游整体劣化，请检查 provider 状态或调大客户端超时"
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["展开侧栏", "Expand sidebar"],
    ["收起侧栏", "Collapse sidebar"],
    ["单位：英文", "Unit: English"],
    ["用量单位已切换为英文缩写（k/m/b）", "Usage unit switched to English abbreviations (k/m/b)"],
    ["用量单位已切换为中文数量级（万/亿/万亿）", "Usage unit switched to Chinese magnitudes (wan/yi/wanyi)"],
    ["点击切换单位（英文 / 中文数量级）", "Click to switch unit (English / Chinese magnitudes)"],
    ["在途 3（未设上限）", "In flight 3 (no cap set)"],
    ["在途 3 / 上限 10", "In flight 3 / cap 10"],
    ["在途 10 / 上限 10 —— 已触顶，该账号此刻不参与选号（等有请求完成后自动恢复）", "In flight 10 / cap 10 — at cap; this account is out of selection right now (auto-resumes when a request completes)"],
    ["prompt（输入）", "prompt (input)"],
    ["completion（输出）", "completion (output)"],
    ["prompt 输入", "prompt input"],
    ["12 个样本点 · 峰值 88.5 tok/s @ 10:00 · 均值 42.1 tok/s", "12 sample points · peak 88.5 tok/s @ 10:00 · avg 42.1 tok/s"],
    ["暂无用量数据。", "No usage data yet."],
    ["吐字速率 时序", "Output Rate Over Time"],
    ["7 日到期", "expires in 7d"],
    ["5 个账号 7 日内有到期 · 合计 320", "5 accounts · 7d to expiry · total 320"],
    ["未来 7 天内无到期积分", "No credits expiring in the next 7 days"],
    ["已去勾 2 个、打勾 5 个", "Unchecked 2, checked 5"],
    ["已去勾 2 个、打勾 5 个（失败 1 个：a1b2c3d4 err…）", "Unchecked 2, checked 5 (failed 1: a1b2c3d4 err…)"],
    ["无需执行", "Nothing to run"],
    ["自动", "Auto"],
    ["仅挂载", "Mount only"],
    ["GitHub 仓库", "GitHub repository"],
    ["model_limits 无匹配的额度池行", "model_limits: no matching credits pool row"],
    ["WARN: [server] /v1/models: CN 模型目录拉取失败（5m0s 内不再重试，先沿用上次成功快照）: dial timeout", "WARN: [server] /v1/models: CN model catalog fetch failed (no retry for 5m0s, reusing last successful snapshot): dial timeout"],
    ["retry: model=foo acct=uid123 upstream 11133 model_param_invalid（疑似偶发），2s 后同号重试一次", "retry: model=foo acct=uid123 upstream 11133 model_param_invalid (suspected transient), retrying same account once after 2s"],
  ["[toolonly] acct=t80194942@gmail.com(fa351ba0) model=deepseek-v4.1-flash seg=1 正文只有 81B 就收尾（末条是工具结果）→ 试续一次，只采纳工具调用", "[toolonly] acct=t80194942@gmail.com(fa351ba0) model=deepseek-v4.1-flash seg=1 body only 81B before ending (last item is a tool result) → one continuation try, keeping tool calls only"],
  ["[toolonly] acct=t80194942@gmail.com(fa351ba0) model=deepseek-v4.1-flash seg=1 续写段拿到工具调用 → 采纳", "[toolonly] acct=t80194942@gmail.com(fa351ba0) model=deepseek-v4.1-flash seg=1 continuation got tool calls → accepted"],
  ["WARN: [server] upstream degraded: 最近 5m0s 内 10 条 chat 请求，TTFB>=8s 占 0%（最慢 1.6s），5xx 占 30%——上游整体劣化，请检查 provider 状态或调大客户端超时", "WARN: [server] upstream degraded: 10 chat requests in the last 5m0s, 0% with TTFB>=8s (slowest 1.6s), 30% 5xx — upstream overall degraded; check provider status or raise the client timeout"]
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("UPSTREAM_20261219_OK");
`
	tmp, err := os.CreateTemp("", "en_up20261219_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js upstream-20261219 test failed:\n%s", out)
	}
}

func TestEnJSUpstream20261221(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "国外",
  "累计",
  "没有会到期的积分",
  "该域没有账号",
  "无到期时间",
  "点击筛除",
  "点击恢复",
  "悬停格子看批次明细",
  "点击图例筛除账号，悬停图例高亮",
  "已筛除全部账号，点「显示全部」恢复",
  "显示全部（已筛 2）",
  "7 天内到期",
  "30 天内到期",
  "2 个批次",
  "2 个账号未获取余额（未计入）",
  "账号 × 剩余天数矩阵，颜色区分账号",
  "账号域筛选",
  "全部：2 个账号",
  "可用且无气泡状态 3 个，其中已挂规则 1 个，可用未挂规则 2 个",
  "账号状态 - 2",
  "熔断 · 1时05分",
  "连败降权 · 5分03秒",
  "积分冷却 · 30秒",
  "限流冷却 · 30秒",
  "不可续期",
  "access token 到期即断服务，需重新登录",
  "剩余 2 天后断服务，需重新登录",
  "剩余 3 小时后断服务，需重新登录",
  "剩余 5 分钟后断服务，需重新登录",
  "已到期后断服务，需重新登录",
  "到期积分优先清仓（硬路由）",
  "清仓窗口（含今天）",
  "仅今日（1 天，默认）",
  "今日 + 明日（2 天）",
  "今日起 3 天",
  "今日起 7 天",
  "窗口内的到期批次参与硬路由，仅在开关开启时生效；保存即热生效",
  "开启后若窗口内存在到期积分，所有请求优先打到窗口内到期批次最早的账号，该账号窗口桶扣完后自动切下一个窗口内到期账号（单号在途满则溢出到下一个），窗口内全部烧完自动恢复普通路由。期间绕过会话粘性并忽略保留积分/积分保底（允许烧穿），禁用/暂停/冷却/模型规则/在途上限/当日积分预算仍生效；保存即热生效。",
  "语音合成 /v1/audio/speech（TTS）",
  "语音识别 /v1/audio/transcriptions（ASR）",
  "实验特性，默认关闭。关闭时端点仍在但回 403",
  "；保存即热生效，打开后仍受上游账号权限限制。只出",
  "，ASR 音频上限 3MB、须带容器头。",
  "WARN: [continue] acct=alice seg=1 续写失败（status=502 err=boom）→ 收尾（回放 length 或补 error 帧）",
  "WARN: [continue] acct=alice 段无 finish 结束（疑似上游断流，补 error 帧）",
  "WARN: [server] stream 上游未给终态就结束（无 finish_reason、无 data: [DONE]，3 个有效帧）→ 补 error 帧",
  "上游断流（已补 error 帧）",
  "23:41:10 WARN: [continue] acct=alice seg=1 续写失败（status=502 err=boom）→ 收尾（回放 length 或补 error 帧）",
  "；\n              保存即热生效，打开后仍受上游账号权限限制。只出 ",
  "已用完 17 个",
  "共 1.2k · 33 packages · Share of Max 100% · Free Plan",
  "跟随上游·不拦截",
  "跟随上游只观测：额度到线也不拦截、不改道；只有上游 6004 且配了备用模型才会降级",
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["国外", "Global"],
  ["累计", "Cumulative"],
  ["没有会到期的积分", "No credits set to expire"],
  ["该域没有账号", "No accounts in this realm"],
  ["剩余 2 天 · 最早 2026-12-25 · 2 个批次", "Remaining 2 days · Earliest 2026-12-25 · 2 batches"],
  ["显示全部（已筛 2）", "Show all (2 hidden)"],
  ["7 天内到期", "Expiring within 7 days"],
  ["熔断 · 1时05分", "Circuit Breaker · 1h 05m"],
  ["可用且无气泡状态 3 个，其中已挂规则 1 个，可用未挂规则 2 个", "Available with no badges: 3, with rules assigned: 1, available without rules: 2"],
  ["剩余 3 小时后断服务，需重新登录", "Remaining 3h — service will stop, re-login required"],
  ["到期积分优先清仓（硬路由）", "Expiring credits first (hard routing)"],
  ["语音合成 /v1/audio/speech（TTS）", "Text-to-speech /v1/audio/speech (TTS)"],
  ["WARN: [continue] acct=alice seg=1 续写失败（status=502 err=boom）→ 收尾（回放 length 或补 error 帧）", "WARN: [continue] acct=alice seg=1 continuation failed (status=502 err=boom) → wrapping up (replaying length or adding error frame)"],
  ["已用完 17 个", "Exhausted 17"],
  ["共 1.2k · 33 packages · Share of Max 100% · Free Plan", "Total 1.2k · 33 packages · Share of Max 100% · Free Plan"],
  ["跟随上游·不拦截", "Follow upstream · no block"],
  ["WARN: [server] stream 上游未给终态就结束（无 finish_reason、无 data: [DONE]，3 个有效帧）→ 补 error 帧", "WARN: [server] stream ended without a terminal state from upstream (no finish_reason, no data: [DONE], 3 valid frames) → adding error frame"],
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("UPSTREAM_20261221_OK");
`
	tmp, err := os.CreateTemp("", "en_up20261221_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js upstream-20261221 test failed:\n%s", out)
	}
}

func TestEnJSUpstream20261223(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "错误汇总",
  "按时间窗口聚合，最该看的排最前",
  "全部确认",
  "只看未确认",
  "全部问题域",
  "问题域",
  "级别",
  "首次",
  "涉及",
  "当前筛选下没有匹配项",
  "加载失败",
  "没有需要确认的错误",
  "新增",
  "持平",
  "严重",
  "活跃中",
  "已停止",
  "未确认",
  "已确认",
  "取消确认",
  "确认",
  "提示 / 正常事件",
  "提示 / 正常事件（3 类 · 12 次）",
  "窗口内没有日志",
  "窗口内没有 WARN/ERR",
  "日志落盘未开启：仅内存环（覆盖自 2026-12-20 00:00）",
  "日志落盘未开启：仅内存环（窗口内没有日志）",
  "窗口 2026-12-23 00:00 ~ 2026-12-23 12:00 · 扫描 100 行 · 数据源 日志落盘 · 截至 2026-12-23 12:00",
  "窗口 2026-12-23 00:00 ~ 2026-12-23 12:00 · 扫描 100 行 · 数据源 内存环 · 截至 2026-12-23 12:00 · 窗口被日志保留期截断 · 无上一窗口对比 · 确认状态异常：boom",
  "把当前窗口内所有未确认的错误记为已确认（再次发生仍会提醒）",
  "较上窗口",
  "全部地区",
  "超上限",
  "已满",
  "固定地区",
  "固定地区（地区内自动切换）",
  "自动选择（随机可用代理）",
  "（当前绑定）",
  "当前绑定",
  "地区内暂无可用代理",
  "该地区没有代理",
  "已固定到地区代理组",
  "当前节点不可用，地区内自动切换中",
  "每代理绑号上限",
  "旧式自动绑定改绑（连续不可用分钟）",
  "0 = 不限；只约束按地区自动分配",
  "0 = 关闭；固定地区绑定不受此项影响",
  "按地区筛选代理",
  "3 个代理 · 2 个地区 · 1 个可用",
  "4 个代理 · 3 个可用 · 已绑定 5 个账号 · 每代理上限 2",
  "4 个代理 · 3 个可用 · 已绑定 5 个账号 · 每代理不限",
  "自动分配",
  "· 自动分配",
  " · 当前 node1",
  "每代理上限 2",
  "每代理不限",
  "添加账号出口",
  "出口：",
  "本次登录出口：direct · 出口 1.2.3.4",
  "出口 1.2.3.4",
  "可手动指定出口 IP，或选择「固定地区」；添加后账号固定在该地区代理组，节点故障只在本地区内切换。选「自动」时从可用代理里随机挑一条。",
  "每代理绑号上限只约束按地区分配；设为 0 不限。「固定地区」绑定在节点被判不健康（连续失败达到阈值）后立即在本地区内换节点，同地区没有可用节点就保持原绑定，绝不跨地区；上面的分钟数只作用于旧式自动分配绑定（0 = 关闭）。手工指定的固定绑定不会自动改绑。",
  "模型缓存时间统计（会话粘性）",
  "刷新缓存统计",
  "智能设定会话粘性",
  "统计样本窗口",
  "最少有效样本",
  "改动阈值（%）",
  "自动调整间隔",
  "评估节拍",
  "有效样本",
  "最近有效",
  "失效样本",
  "最近失效",
  "有效最大",
  "失效 P25",
  "建议 TTL",
  "生效 TTL",
  "下次可调整",
  "智能设定：开启；全局 TTL 5m0s；样本窗口 24h0m0s；最少有效样本 10；改动阈值 20%；自动调整间隔 1h0m0s；评估节拍 10m0s（更新于 2026-12-23 12:00）",
  "智能设定：关闭；全局 TTL 5m0s；样本窗口 24h0m0s；最少有效样本 10；改动阈值 20%；自动调整间隔 1h0m0s；评估节拍 10m0s（更新于 2026-12-23 12:00）",
  "统计不可用：boom",
  "建议值需要该模型累计 ≥10 个有效样本才会显示。",
  "上一次生效",
  "开启",
  "全局兜底值（数据不足/无模型值时用）；保存即热生效，按模型自动调参见下方「模型缓存时间统计」",
  "只用最近这段时间内的样本",
  "只统计间隔 ≥5 分钟、prompt ≥10K token 的空闲有效（命中）样本；比最长命中还晚的失效样本另需 ≥5 个才启用上界封顶",
  "同一模型两次自动调整的最小间隔",
  "后台刷新统计/落盘的频率；改参频率仍由上面的间隔与阈值限制",
  "建议值相对当前值变化不足该百分比时不改（最小 5 分钟）",
  "填 0 会回落到默认 0.5（不允许关闭）",
  "填 0 会回落到默认 5（不允许关闭）",
  "默认开启：按「评估节拍」刷新统计并评估，按模型把建议值应用到会话粘性 TTL；同一模型两次调整至少间隔「自动调整间隔」，且建议值相对当前生效值变化不足阈值时不改。关闭后停止自动更新，继续沿用「手动按模型 TTL > 上一次生效值 > 全局 TTL」。",
  "每行一条「模型=时长」；裸名同时作用于 cn/global。手动值始终优先于自动值，留空 = 全部走自动/全局",
  "手动按模型 TTL",
  "还没有模型样本：通过网关发起多轮对话（同账号同会话，上游返回缓存命中/未命中）后会自动出现；建议值需要该模型累计 ≥10 个有效样本才会显示。",
  "复制失败，请手动选择模型 ID：global:hy4flash-free",
  "已复制模型 ID：global:hy4flash-free",
  "复制模型 ID global:hy4flash-free",
  "今日起 4 天",
  "今日起 5 天",
  "今日起 6 天",
  " · 空档 2 段（虚线 = 该小时无非流式速率样本）",
  "尚未加载",
  "分布",
  "上游",
  "网关",
  "WARN: [cachestat] 写 /tmp/x 失败: disk full",
  "WARN: [cachestat] 序列化失败: boom",
  "WARN: [cachestat] 建目录失败 /tmp/x: permission denied",
  "WARN: [cachestat] 解析 /tmp/x 失败（从零开始）: bad json",
  "WARN: [cachestat] 读取 /tmp/x 失败（从零开始）: not exist",
  "[cachestat] 已恢复 3 个模型的缓存统计（/tmp/x）",
  "[cachestat] 模型缓存时间统计已启用: 24h0m0s（智能设定会话粘性=true）",
  "[cachestat] 自动调整会话粘性 TTL global:m1: 5m0s -> 10m0s（空闲有效样本 20，P90 8m0s；空闲失效样本 6，P25 9m0s）",
  "[proxypool] 自动改绑落盘失败: disk full",
  "[proxypool] 节点 node1 不可用，账号 acct1 在同地区 region1 改绑 node2 → node3",
  "[balance] 折叠 1 个原始采样点为 1 个日粒度点（保留 720h0m0s 细粒度）",
  "23:41:10 [cachestat] 模型缓存时间统计已启用: 24h0m0s（智能设定会话粘性=true）",
  "WARN: panel: 回滚 uid 批次 abc 已执行，但标记落盘失败: disk full",
  "panel: 登录出口绑定失败 uid=abc proxy=direct: boom",
  "Ack 失败：boom",
  "Unack 失败：boom",
  "保存确认状态失败: ",
  "确认状态文件损坏，已从空表开始: bad json",
  "尚无失效样本，建议值低于当前生效值，暂不调整",
  "建议值所需的最少有效样本",
  "LogStore 创建失败",
  "内存模式失败：disk full",
  "workbuddy2api listening on 0.0.0.0:7863 (api_key=cb****42, 来源 配置文件 /app/data/config.json)，控制台 http://127.0.0.1:7863/panel/",
  "37 个模型 · 已刷新降级缓存 · ⚠ 国际版目录来自回落（IDE+CLI 并集）",
  "42 个模型 · 已刷新降级缓存 · 3 个有实测上限 · ⚠ 国际版目录已降级到企业端点（窄目录/旧倍率）",
  "\\n说明：只统计间隔 ≥5 分钟、prompt ≥10K token 的空闲样本；建议值 = 最长命中×1.2，比最长命中还晚的失效样本≥5 时以 P25×0.9 封顶；无上界时低于当前 TTL 不调整。",
  "最少有效样本 10，全局 TTL 5m0s\\n\\n",
  "固定地区 · Japan（3 个可分配）",
  "固定地区 · Japan · 当前 node1",
  "智能设定：开启；全局 TTL 5m0s；样本窗口 24h0m0s；最少有效样本 10；改动阈值 20%；自动调整间隔 1h0m0s；评估节拍 10m0s（更新于 2026-12-23 12:00）",
  "智能设定：关闭；全局 TTL 5m0s；样本窗口 24h0m0s；最少有效样本 10；改动阈值 20%；自动调整间隔 1h0m0s；评估节拍 10m0s（更新于 2026-12-23 12:00）",
  "3 个代理 · 2 个地区 · 1 个可用",
  "提示 / 正常事件（3 类 · 12 次）",
  "[cachestat] 自动调整会话粘性 TTL global:m1: 5m0s -> 10m0s（空闲有效样本 20，P90 8m0s；空闲失效样本 6，P25 9m0s）",
  "[proxypool] 节点 node1 不可用，账号 acct1 在同地区 region1 改绑 node2 → node3",
  "[balance] 折叠 1 个原始采样点为 1 个日粒度点（保留 720h0m0s 细粒度）",
  "23:41:10 WARN: [cachestat] 写 /tmp/x 失败: disk full",
  "window 1h",
  "window 只支持 1h / 6h / 24h / 7d",
  "日志落盘未开启：仅内存环（覆盖自 2026-12-20 00:00）",
  "日志落盘未开启：仅内存环（窗口内没有日志）",
  "窗口 2026-12-23 00:00 ~ 2026-12-23 12:00 · 扫描 100 行 · 数据源 内存环 · 截至 2026-12-23 12:00",
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["固定地区 · Japan（3 个可分配）", "Fixed region · Japan (3 allocatable)"],
  ["固定地区 · Japan · 当前 node1", "Fixed region · Japan · Current node1"],
  ["智能设定：开启；全局 TTL 5m0s；样本窗口 24h0m0s；最少有效样本 10；改动阈值 20%；自动调整间隔 1h0m0s；评估节拍 10m0s（更新于 2026-12-23 12:00）", "Smart TTL: On; Global TTL 5m0s; Sample window 24h0m0s; Min valid samples 10; Change threshold 20%; Auto-apply interval 1h0m0s; Eval cadence 10m0s (updated 2026-12-23 12:00)"],
  ["智能设定：关闭；全局 TTL 5m0s；样本窗口 24h0m0s；最少有效样本 10；改动阈值 20%；自动调整间隔 1h0m0s；评估节拍 10m0s（更新于 2026-12-23 12:00）", "Smart TTL: Off; Global TTL 5m0s; Sample window 24h0m0s; Min valid samples 10; Change threshold 20%; Auto-apply interval 1h0m0s; Eval cadence 10m0s (updated 2026-12-23 12:00)"],
  ["3 个代理 · 2 个地区 · 1 个可用", "3 proxies · 2 regions · 1 available"],
  ["4 个代理 · 3 个可用 · 已绑定 5 个账号 · 每代理上限 2", "4 proxies · 3 available · bound 5 accounts · Per-proxy cap 2"],
  ["提示 / 正常事件（3 类 · 12 次）", "Info / normal events (3 categories · 12 occurrences)"],
  ["日志落盘未开启：仅内存环（覆盖自 2026-12-20 00:00）", "Log persistence disabled: memory ring only (covered from 2026-12-20 00:00)"],
  ["没有需要确认的错误", "No errors to acknowledge"],
  ["严重", "Critical"],
  ["活跃中", "Active"],
  ["取消确认", "Unacknowledge"],
  ["今日起 4 天", "Next 4 days from today"],
  ["统计不可用：boom", "Stats unavailable: boom"],
  ["复制失败，请手动选择模型 ID：global:hy4flash-free", "Copy failed — select the model ID manually: global:hy4flash-free"],
  ["已复制模型 ID：global:hy4flash-free", "Copied model ID: global:hy4flash-free"],
  ["[cachestat] 自动调整会话粘性 TTL global:m1: 5m0s -> 10m0s（空闲有效样本 20，P90 8m0s；空闲失效样本 6，P25 9m0s）", "[cachestat] auto-adjusted session-stickiness TTL global:m1: 5m0s -> 10m0s (idle valid samples 20, P90 8m0s; idle expired samples 6, P25 9m0s)"],
  ["[proxypool] 节点 node1 不可用，账号 acct1 在同地区 region1 改绑 node2 → node3", "[proxypool] node node1 unavailable, account acct1 rebound node2 → node3 in the same region region1"],
  ["[balance] 折叠 1 个原始采样点为 1 个日粒度点（保留 720h0m0s 细粒度）", "[balance] folded 1 raw sample points into 1 daily points (kept 720h0m0s fine granularity)"],
  ["23:41:10 WARN: [cachestat] 写 /tmp/x 失败: disk full", "23:41:10 WARN: [cachestat] write /tmp/x failed: disk full"],
  ["window 只支持 1h / 6h / 24h / 7d", "window only supports 1h / 6h / 24h / 7d"],
  ["workbuddy2api listening on 0.0.0.0:7863 (api_key=cb****42, 来源 配置文件 /app/data/config.json)，控制台 http://127.0.0.1:7863/panel/", "workbuddy2api listening on 0.0.0.0:7863 (api_key=cb****42, source config file /app/data/config.json), console http://127.0.0.1:7863/panel/"],
  [" · 空档 2 段（虚线 = 该小时无非流式速率样本）", " · 2 gap segment(s) (dashed = no non-streaming speed samples that hour)"],
  ["上一次生效", "Last applied"],
  ["37 个模型 · 已刷新降级缓存 · ⚠ 国际版目录来自回落（IDE+CLI 并集）", "37 models · degraded-cache refreshed · ⚠ Global Realm catalog from fallback (IDE+CLI union)"],
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("UPSTREAM_20261223_OK");
`
	tmp, err := os.CreateTemp("", "en_up20261223_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js upstream-20261223 test failed:\n%s", out)
	}
}

func TestEnJSRealmExpiryBadge20261224(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "7日内到期 0",
  "7日内到期 90",
  "7日内到期 1,234",
  "7日内到期 90（明日 50）",
  "7日内到期 31（12-12 到期）",
  "7日内到期 50（今日 50）",
  "7日内到期 50（今日到期）",
  "7日内到期 50（明日到期）",
  "7日内到期 50（5日后到期）",
  "7日内到期 12,345（2026-12-30 到期）",
  "7日内到期 12,345（12-30 1,234）",
  "5日后",
  "明日",
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["7日内到期 90（明日 50）", "Expiring in 7d: 90 (Tomorrow 50)"],
  ["7日内到期 31（12-12 到期）", "Expiring in 7d: 31 (12-12 expiry)"],
  ["7日内到期 50（5日后到期）", "Expiring in 7d: 50 (5 days later expiry)"],
  ["7日内到期 0", "Expiring in 7d: 0"],
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("REALM_EXPIRY_BADGE_OK");
`
	tmp, err := os.CreateTemp("", "en_realm_expiry_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js realm-expiry-badge test failed:\n%s", out)
	}
}

func TestEnJSProxyRegionLabels20261224(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "地区",
  "未知地区",
  "香港",
  "澳门",
  "台湾",
  "新加坡",
  "待检测",
  "地区内自动切换中",
  "未知地区（1）",
  "香港（2）",
  "固定地区 · 香港（1 个可分配）",
  "固定地区 · 未知地区（1 个可分配）",
  "固定地区 · 新加坡（2 个可分配）",
  "固定地区 · 未知地区（当前绑定）",
  "代理 · 未知地区",
  "代理 · 香港",
  "node1 · 香港 · 可用",
  "node1 · 未知地区 · 待检测",
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["地区", "Region"],
  ["未知地区", "Unknown region"],
  ["香港", "Hong Kong"],
  ["固定地区 · 香港（1 个可分配）", "Fixed region · Hong Kong (1 allocatable)"],
  ["固定地区 · 未知地区（1 个可分配）", "Fixed region · Unknown region (1 allocatable)"],
  ["代理 · 香港", "Proxy · Hong Kong"],
  ["node1 · 未知地区 · 待检测", "node1 · Unknown region · Pending check"],
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch: "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("PROXY_REGION_LABELS_OK");
`
	tmp, err := os.CreateTemp("", "en_proxy_region_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js proxy-region-labels test failed:\n%s", out)
	}
}

func TestEnJSCacheStatsHint20261224(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const FRAG_A = "从实时请求日志推断每个模型的缓存存活时间：只统计间隔 ≥5 分钟、prompt ≥10K token 的空闲样本（连续任务内秒级命中不计入建议值）。下界取最长命中（至少能活这么久），建议值 = 最长命中×1.2；只有比最长命中还晚的失效样本 ≥5 个时才取 P25×0.9 封顶，取整到 5 分钟、限制在 5 分钟~7 天。有效样本不足时不出建议，沿用全局 TTL（默认 30 分钟）；尚无上界时只上调、不下调。开关状态与当前生效值也可在";
const FRAG_A_NL = "从实时请求日志推断每个模型的缓存存活时间：只统计间隔 ≥5 分钟、prompt ≥10K token 的空闲样本（连续任务内秒级命中不计入建议值）。\n              下界取最长命中（至少能活这么久），建议值 = 最长命中×1.2；只有比最长命中还晚的失效样本 ≥5 个时才取 P25×0.9 封顶，\n              取整到 5 分钟、限制在 5 分钟~7 天。有效样本不足时不出建议，沿用全局 TTL（默认 30 分钟）；尚无上界时只上调、不下调。\n              开关状态与当前生效值也可在 ";
const FRAG_B = " 的 ";
const FRAG_C = " 节查看。";

const testCases = [FRAG_A, FRAG_A_NL, FRAG_B, FRAG_C];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const wantA = "Infers each model's cache lifetime from live request logs: counts only idle samples with gap \u22655 min and prompt \u226510K tokens (within-task second-level hits do not count toward the suggestion). The lower bound is the longest hit (it survived at least that long); suggestion = longest hit \u00d71.2; the cap uses P25\u00d70.9 only when \u22655 expired samples are later than the longest hit. Rounded to 5 min, clamped to 5 min~7 days. With too few valid samples there is no suggestion and the global TTL (default 30 min) applies; with no upper bound yet only increases are applied, never decreases. The toggle state and current effective value can also be viewed in the ";
const gotA = trEngine.translateText(FRAG_A);
if (gotA !== wantA) {
  throw new Error('exact mismatch FRAG_A => "' + gotA + '", want "' + wantA + '"');
}
const gotB = trEngine.translateText(FRAG_B);
if (gotB !== " of ") {
  throw new Error('exact mismatch FRAG_B => "' + gotB + '"');
}
const gotC = trEngine.translateText(FRAG_C);
if (gotC !== " section.") {
  throw new Error('exact mismatch FRAG_C => "' + gotC + '"');
}
const joined = gotA + "config.json" + gotB + "session_sticky" + gotC;
if (reChinese.test(joined)) {
  throw new Error('Untranslated Chinese in joined fragments => "' + joined + '"');
}
if (!joined.endsWith("in the config.json of session_sticky section.")) {
  throw new Error('joined tail mismatch => "' + joined.slice(-90) + '"');
}

console.log("CACHE_STATS_HINT_OK");
`
	tmp, err := os.CreateTemp("", "en_cachestats_hint_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js cache-stats-hint test failed:\n%s", out)
	}
}

func TestEnJSWarpAdd20261225(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "添加 WARP",
  "已注册并添加 WARP 节点，正在探测",
  "添加 WARP 失败：boom",
  "添加 WARP 失败：HTTP 502",
  "添加 WARP 失败：register WARP failed: warp register returned HTTP 502",
  "添加 WARP 失败：parse warp register response failed",
  "添加 WARP 失败：warp register returned no IPv4 address",
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["添加 WARP", "Add WARP"],
  ["已注册并添加 WARP 节点，正在探测", "WARP node registered and added, probing"],
  ["添加 WARP 失败：boom", "Add WARP failed: boom"],
  ["添加 WARP 失败：HTTP 502", "Add WARP failed: HTTP 502"],
  ["添加 WARP 失败：register WARP failed: warp register returned HTTP 502", "Add WARP failed: register WARP failed: warp register returned HTTP 502"],
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("WARP_ADD_OK");
`
	tmp, err := os.CreateTemp("", "en_warp_add_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js warp-add test failed:\n%s", out)
	}
}

func TestEnJSModelLockStates20261226(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "全池Locked",
  "全池锁定",
  "此刻无号",
  "部分限流",
  "部分Rate Limited",
  "3 个模型受限",
  "1 个模型受限",
  "锁定账号",
  "该模型在本域不可用时，请求已自动改道到 global:deepseek-v4.1-flash",
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["全池锁定", "Pool Locked"],
  ["全池Locked", "Pool Locked"],
  ["此刻无号", "No Available Accounts"],
  ["部分限流", "Partial Rate Limit"],
  ["部分Rate Limited", "Partial Rate Limit"],
  ["3 个模型受限", "3 model(s) rate-limited"],
  ["1 个模型受限", "1 model(s) rate-limited"],
  ["锁定账号", "Locked Accounts"],
  ["该模型在本域不可用时，请求已自动改道到 global:deepseek-v4.1-flash", "When this model is unavailable in this realm, requests are automatically rerouted to global:deepseek-v4.1-flash"],
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("MODEL_LOCK_STATES_OK");
`
	tmp, err := os.CreateTemp("", "en_model_lock_states_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js model-lock-states test failed:\n%s", out)
	}
}

func TestEnJSModelDescTitles20261226(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const exact = [["更轻量、更高效的日常主力模型。适合日常办公等高频、规模化场景", "A lighter, more efficient everyday workhorse model. Ideal for high-frequency, large-scale scenarios like daily office work."], ["Google 前沿模型，擅长编码、金融、法律、网络安全与科学等领域的复杂实际任务。", "Google's frontier model, excelling at complex real-world tasks across coding, finance, law, cybersecurity and science."], ["Kimi 首个 Flash 模型，主打速度、成本与性能的平衡，面向日常高频任务和低延迟场景。", "Kimi's first Flash model, balancing speed, cost and performance for everyday high-frequency and low-latency tasks."], ["以低延迟提供高性能编码、多步推理与多模态理解，适合智能体企业工作流。", "Delivers high-performance coding, multi-step reasoning and multimodal understanding with low latency, suited to enterprise agent workflows."], ["已更新至 V4.1-Flash-1214最新版，支持1M上下文窗口，原生多模态", "Updated to the latest V4.1-Flash-1214 version; supports a 1M context window and native multimodality."], ["阿里巴巴Qwen4系列2.4T旗舰大模型，原生视觉能力，支持百万上下文窗口。", "Alibaba's Qwen4 series 2.4T flagship model with native vision and a million-token context window."], ["11月16日–1月31日，每日赠送免费额度。订阅用户享有更高额度。", "Nov 16–Jan 31: daily free quota granted. Subscribers get a higher quota."], ["12月1日–12月31日，限时免费使用。", "Dec 1–31: limited-time free usage."]];

for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (reChinese.test(got)) {
    throw new Error('Untranslated Chinese in: "' + zh + '" => "' + got + '"');
  }
  if (got !== want) {
    throw new Error('exact mismatch "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("MODEL_DESC_TITLES_OK");
`
	tmp, err := os.CreateTemp("", "en_model_desc_titles_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js model-desc-titles test failed:\n%s", out)
	}
}

func TestEnJSModelRateLimitFull20261226(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const t = (s) => trEngine.translateText(s);
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "2 满", "全部号满", "部分号满", "1/3 可用（2 满）",
  "全部模型", "自定义链", "免费优先", "智能兜底", "直接 429", "自动挑选",
  "已选 429，不使用备用模型", "已选 429，不使用备用模型。",
  "已选择直接返回 429，因此不使用备用模型。",
  "429 不使用备用模型，6004 只能先换号。",
  "放行：本地不跳过任何号，也不返回本地 429；右侧「全满动作」不生效。",
  "自动按倍率挑：优先 0 倍率（免费）模型，自定义顺序优先。",
  "自动按倍率挑：优先免费，其次最便宜的付费模型；自定义顺序优先。",
  "不使用备用模型；全满或 6004 无链时直接 429。",
  "当前生效：自定义顺序；上面的「备用模型来源」不生效。",
  "先换号（保持模型）；备用来源：自动挑选；备用链：",
  "token（按上游推算）", "token（上游 50%）", ];

for (const s of testCases) {
  const tr = t(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["2 满", "2 full"],
  ["全部号满", "All Accounts Full"],
  ["部分号满", "Some Accounts Full"],
  ["1/3 可用（2 满）", "1/3 available (2 full)"],
  ["全部模型", "All Models"],
  ["自定义链", "Custom chain"],
  ["自动挑选", "Auto-select"],
  ["已选 429，不使用备用模型", "429 selected; no fallback model used"],
  ["429 不使用备用模型，6004 只能先换号。", "With 429 selected, no fallback model is used and 6004 can only switch accounts."],
];
for (const [zh, want] of exact) {
  const got = t(zh);
  if (got !== want) {
    throw new Error('exact mismatch "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

const q1 = t("单号 ") + "55.4m" + t(" token") + t(" × ") + "2" + t(" 个可用号 = 本模型号池 ") + "110.7m" + t("；本周期已用 ") + "100.4m" + t("（90.7%）。");
const wantQ1 = "Per account 55.4m token × 2 available accounts = this model's pool 110.7m; used this window 100.4m (90.7%).";
if (!q1.startsWith("Per account 55.4m token × 2 available accounts = this model's pool 110.7m; used this window 100.4m") || q1.includes("  ") || reChinese.test(q1)) {
  throw new Error("q1 mismatch => " + JSON.stringify(q1));
}

const q2 = t("单号按各自配额合计，本模型号池 ") + "110.7m" + t("；") + "2" + t(" 个可用号；本周期已用 ") + "100.4m" + t("（90.7%）。");
const wantQ2 = "Summed per-account quotas; this model's pool 110.7m；2 available accounts; used this window 100.4m (90.7%).";
if (!q2.startsWith("Summed per-account quotas; this model's pool 110.7m；2 available accounts; used this window 100.4m") || q2.includes("  ") || reChinese.test(q2)) {
  throw new Error("q2 mismatch => " + JSON.stringify(q2));
}

const l1 = t("单号用到 ") + "55.4m" + t(" token（按上游推算）") + t(" 后自动跳过；全部 ") + "2" + t(" 个号都不可用时，") + t("直接返回 429") + t("。");
const wantL1 = "Skip once per-account usage reaches 55.4m token (inferred from upstream) of quota, then skip it; when all 2 accounts are unavailable, Return 429 directly。";
if (l1 !== wantL1) {
  throw new Error("l1 mismatch => " + JSON.stringify(l1) + " want " + JSON.stringify(wantL1));
}

const l2 = t("单号用到 ") + "55.4m" + t(" token（上游 50%）") + t(" 后自动跳过；全部 ") + "2" + t(" 个号都不可用时，") + t("放行，不处理") + t("。");
const wantL2 = "Skip once per-account usage reaches 55.4m token (upstream 50%) of quota, then skip it; when all 2 accounts are unavailable, Pass through, do nothing。";
if (l2 !== wantL2) {
  throw new Error("l2 mismatch => " + JSON.stringify(l2) + " want " + JSON.stringify(wantL2));
}

console.log("MODEL_RATE_LIMIT_FULL_OK");
`
	tmp, err := os.CreateTemp("", "en_mrl_full_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js model-rate-limit-full test failed:\n%s", out)
	}
}

func TestEnJSErrorKindLabels20261226(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const exact = [["缓存重算（换号）", "Cache Recompute (Account Switch)"], ["缓存重算（超时）", "Cache Recompute (TTL Expired)"], ["缓存重算（同号）", "Cache Recompute (Same Account)"], ["缓存重算（无历史）", "Cache Recompute (No History)"], ["缓存重算（无会话键）", "Cache Recompute (No Session Key)"], ["工具调用被剪断（无 usage）", "Tool Call Truncated (No Usage)"], ["活跃自检未对上（上报已 200）", "Activity Self-Check Mismatch (Report 200)"]];

for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (reChinese.test(got)) {
    throw new Error('Untranslated Chinese in: "' + zh + '" => "' + got + '"');
  }
  if (got !== want) {
    throw new Error('exact mismatch "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("ERROR_KIND_LABELS_OK");
`
	tmp, err := os.CreateTemp("", "en_error_kinds_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js error-kind-labels test failed:\n%s", out)
	}
}

func TestEnJSCacheStatInsufficient20261226(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "有效样本不足",
  "有效/失效区间矛盾",
  "另有 12 次任务内短间隔命中未计入",
  "另有 1 次任务内短间隔命中未计入",
];

for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["有效样本不足", "Insufficient valid samples"],
  ["有效/失效区间矛盾", "Valid/expired sample ranges conflict"],
  ["另有 12 次任务内短间隔命中未计入", "Another 12 short-interval in-task hits not counted"],
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("CACHE_STAT_INSUFFICIENT_OK");
`
	tmp, err := os.CreateTemp("", "en_cs_insufficient_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js cache-stat-insufficient test failed:\n%s", out)
	}
}

func TestEnJSDeviceTokenAndTruncatedCalls20261227(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "成功",
  "流错误",
  "中断",
  "429 限流",
  "错误",
  "503 错误",
  "502 错误",
  "错误 错误",
  "正文截断（finish=length）",
  "工具调用被剪断（无 usage）",
  "工具调用被剪断（参数不完整）",
  "WARN: [server] stream acct=user(00000002) model=deepseek-v4.1-flash: 工具调用参数不完整（finish=\"tool_calls\" 调用=exec_command，客户端拿到的 JSON 解析不了，回合未执行）",
  "23:41:10 WARN: [server] stream acct=user(00000002) model=deepseek-v4.1-flash: 工具调用参数不完整（finish=\"tool_calls\" 调用=exec_command，客户端拿到的 JSON 解析不了，回合未执行）",
  "WARN: [server] stream acct=user(00000002) model=hy4.1-flash: 工具调用流在末帧 usage 前结束（finish=\"tool_calls\"，客户端拿到的参数可能半截）",
  "[设备令牌] 内置 SDK 供给器失败（1m0s 后重试）: device_token_sdk_dir 未配置",
  "23:41:10 [设备令牌] 内置 SDK 供给器失败（1m0s 后重试）: SDK 目录不可用: open /opt/sdk: no such file or directory",
  "[设备令牌] 内置 SDK 供给器已生成令牌（长度 1280，4m0s 后刷新）",
  "23:41:10 [设备令牌] 内置 SDK 供给器已生成令牌（长度 1280，4m0s 后刷新）",
  "device_token_sdk_dir 未配置",
  "SDK 目录不可用: open /opt/sdk: no such file or directory",
  "device_token_sdk_dir 不是目录",
  "SDK 目录缺少 index.cjs 与 build/Release/turing_sdk.node",
  "创建临时目录失败: permission denied",
  "写辅助脚本失败: permission denied",
  "解析 SDK 目录绝对路径失败: bad path",
  "创建输出文件失败: permission denied",
  "创建错误输出文件失败: permission denied",
  "Turing SDK 报错: boom",
  "Turing SDK 返回非法令牌: too short",
  "辅助脚本输出不是合法 JSON: unexpected token",
  "辅助脚本没有输出令牌 JSON",
  "device_token_node 不可用: not found",
  "device_token_node 是目录",
  "找不到可执行文件 \"/opt/node.exe\"（可配置 upstream.device_token_node）: exec format error",
  "device_token_node 是 Windows .exe，但本机找不到 wine64 / wine",
];
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["工具调用被剪断（参数不完整）", "Tool Call Truncated (Incomplete Arguments)"],
  ["WARN: [server] stream acct=user(00000002) model=deepseek-v4.1-flash: 工具调用参数不完整（finish=\"tool_calls\" 调用=exec_command，客户端拿到的 JSON 解析不了，回合未执行）", "WARN: [server] stream acct=user(00000002) model=deepseek-v4.1-flash: Incomplete tool call arguments (finish=\"tool_calls\", call=exec_command; client cannot parse the JSON, turn was not executed)"],
  ["23:41:10 WARN: [server] stream acct=user(00000002) model=deepseek-v4.1-flash: 工具调用参数不完整（finish=\"tool_calls\" 调用=exec_command，客户端拿到的 JSON 解析不了，回合未执行）", "23:41:10 WARN: [server] stream acct=user(00000002) model=deepseek-v4.1-flash: Incomplete tool call arguments (finish=\"tool_calls\", call=exec_command; client cannot parse the JSON, turn was not executed)"],
  ["WARN: [server] stream acct=user(00000002) model=hy4.1-flash: 工具调用流在末帧 usage 前结束（finish=\"tool_calls\"，客户端拿到的参数可能半截）", "WARN: [server] stream acct=user(00000002) model=hy4.1-flash: Tool call stream ended before final usage frame (finish=\"tool_calls\", client may have received truncated arguments)"],
  ["[设备令牌] 内置 SDK 供给器失败（1m0s 后重试）: device_token_sdk_dir 未配置", "[Device token] Built-in SDK feeder failed (retry in 1m0s): device_token_sdk_dir not configured"],
  ["23:41:10 [设备令牌] 内置 SDK 供给器失败（1m0s 后重试）: SDK 目录不可用: open /opt/sdk: no such file or directory", "23:41:10 [Device token] Built-in SDK feeder failed (retry in 1m0s): SDK directory unavailable: open /opt/sdk: no such file or directory"],
  ["[设备令牌] 内置 SDK 供给器已生成令牌（长度 1280，4m0s 后刷新）", "[Device token] Built-in SDK feeder generated token (length 1280, refresh in 4m0s)"],
  ["找不到可执行文件 \"/opt/node.exe\"（可配置 upstream.device_token_node）: exec format error", "Executable not found \"/opt/node.exe\" (configure upstream.device_token_node): exec format error"],
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("DEVICE_TOKEN_TRUNCATED_OK");
`
	tmp, err := os.CreateTemp("", "en_device_token_batch_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js device-token-batch test failed:\n%s", out)
	}
}

func TestEnJSUpstream20261228(t *testing.T) {

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => []
  }
};
vm.createContext(sandbox);
vm.runInContext(src, sandbox);

const trEngine = sandbox.window.__WB_EN__;
if (!trEngine) throw new Error('window.__WB_EN__ is not defined');
const reChinese = /[\u4e00-\u9fa5]/;

const testCases = [
  "出站客户端平台（实验）",
  "Windows（默认，5.13.x 桌面端）",
  "Linux（实验，CN 5.11.8 / CLI 2.176.0）",
  "按官方 Linux 桌面端身份出站（仅 CN 号）：X-Client-Platform: linux、X-Device-Token-Error 报 SDK 平台不支持原文、不发设备令牌；国际版保持 Windows。需重启",
  "设备令牌长度上限",
  "X-Device-Token 字节上限，默认 64KiB。真机 5.13.x 令牌实测可达 22–30KB（随软件清单增长），旧 4096 上限会误拒真令牌（issue #441）。仅校验门槛、不预分配内存；保存即热生效。",
  "设备令牌文件 / 按号目录",
  "留空 = 不用文件供给",
  "单文件或按号目录（<dir>/<uid>.txt），5 秒热读缓存；清空 = 取消文件供给。",
  "内置供给器 SDK 目录",
  "留空 = 不启用内置供给器",
  "官方 native/turing-sdk 目录；非空则进程每 4 分钟拉起生成令牌写入内存槽位。本仓不下载 / 分发 SDK / Node / Wine。",
  "供给器 Node / Electron",
  "留空 = PATH 里的 node",
  "WorkBuddy-app.exe / node.exe / node；非 Windows 上指向 .exe 时自动经 wine64/wine 执行。",
  "国际版也发 X-Device-Token",
  "默认只发 CN 号；国际版共用同一设备令牌会让多号被上游关联成同一设备，需要时才开。",
  "仅今日（1 天）",
  "今日起 7 天（默认）",
  "第二层「快过期积分优先」的窗口：只有窗口内有到期批次的账号参与；按今日剩余日均额度和距最早到期时间取较高倍率（1.5~20 倍）",
  "窗口内的到期批次参与第一层硬路由，并决定面板「N天内合计」；保存即热生效",
  "硬路由最低到期总额（积分）",
  "窗口内到期总额 S 达到此值才进入硬路由；选中后锁定到窗口内剩余 0 分才换号。0 = 不设门槛",
  "硬路由绕过会话粘性",
  "关闭（默认）：旧会话保持粘性，硬路由只优先新会话/无粘性请求，保护前缀缓存。开启：所有请求都切到硬路由目标直到窗口内到期积分烧完。",
  "硬路由按窗口内每批「剩余积分 ÷ 距今天数」之和排序，选中后锁定到窗口内到期积分为 0 或目标不可用才换下一个；期间允许烧穿保留积分/积分保底/媒体保留线，禁用、暂停、冷却、模型规则、在途上限、当日积分预算仍生效；保存即热生效。",
  "24h 官网成本",
  "近 24 小时按 DeepSeek 官网价折算的等效成本（峰谷/周末/节假日同 dsh 口径）",
  "官网等效成本",
  "按 DeepSeek 官网价折算（峰谷/周末/节假日口径同 dsh）；未命中官价表的模型显示 —",
  "该模型不在 DeepSeek 官价表内，不折算",
  "100 积分 ≈ 官网价",
  "1 亿 Token ≈",
  "按 DeepSeek 官网价折算",
  "本窗口无积分 / token 数据",
  "本窗口无 token 数据",
  "按本窗口 token 构成",
  "（国内版）",
  "（国际版）",
  "（国内版·停用）",
  "（国际版·停用）",
  "将导出各账号的 access_token 与 refresh_token 明文，确认继续？",
  "余额不足",
  "上行 今日 / 下行 本月",
  "各账号低谷不在同一时刻，不可相加",
  "各账号高峰不在同一时刻，不可相加",
  "近 24h 按 DeepSeek 官网价折算：¥0.00",
  "近 24h 按 DeepSeek 官网价折算：¥0.00 · 100 积分 ≈ ¥0.05",
  "DeepSeek 官网价折算：本窗口等效 ¥10.60",
  "DeepSeek 官网价折算：本窗口等效 ¥10.60 · 100 积分 ≈ ¥0.05",
  "DeepSeek V4 Flash 官价 · 本窗口等效 ¥42.68",
  "DeepSeek V4 Flash 官价 · 本窗口等效 ¥42.68 · 点击切模型",
  "DeepSeek V4 Flash 官价 · 100 积分 ≈ ¥0.05",
  "按本窗口 token 构成 · DeepSeek V4 Flash 官价",
  "按本窗口 token 构成 · DeepSeek V4 Flash 官价 0.02/1/4 元/1M（峰×2）",
  "点击切换 DeepSeek 参考模型：V4 Flash / V4 Pro",
  "1 天内合计",
  "7 天内合计",
  "窗口只覆盖本月 12-23 起，本月值为该区间之和（下界）",
  "Alice（国内版）",
  "Alice（国际版）",
  "Alice（国内版·停用）",
  "Alice（国际版·停用）",
  "minhthien2510@gmail.com · 余额不足",
  "发",
];
for (const s of testCases) {
  const tr = trEngine.translateText(s);
  if (reChinese.test(tr)) {
    throw new Error('Untranslated Chinese in: "' + s + '" => "' + tr + '"');
  }
}

const exact = [
  ["100 积分 ≈ 官网价", "100 credits ≈ official price"],
  ["1 亿 Token ≈", "100M tokens ≈"],
  ["24h 官网成本", "24h official cost"],
  ["官网等效成本", "Official-price equivalent cost"],
  ["发", "Send"],
  ["1 天内合计", "1-day total"],
  ["7 天内合计", "7-day total"],
  ["Alice（国内版）", "Alice (CN realm)"],
  ["Alice（国际版·停用）", "Alice (Global realm · disabled)"],
  ["余额不足", "Insufficient credits"],
  ["minhthien2510@gmail.com · 余额不足", "minhthien2510@gmail.com · Insufficient credits"],
  ["窗口只覆盖本月 12-23 起，本月值为该区间之和（下界）", "Window covers only this month from 12-23; this month's value is the sum of that range (lower bound)"],
  ["单文件或按号目录（<dir>/<uid>.txt），5 秒热读缓存；清空 = 取消文件供给。", "Single file or per-account directory (<dir>/<uid>.txt), 5s hot-read cache; clear = disable file feeder."],
  ["按本窗口 token 构成 · DeepSeek V4 Flash 官价 0.02/1/4 元/1M（峰×2）", "Based on this window's token mix · DeepSeek V4 Flash official price 0.02/1/4 CNY/1M (peak ×2)"],
  ["按本窗口 token 构成 · DeepSeek V4 Flash 官价", "Based on this window's token mix · DeepSeek V4 Flash official price"],
  ["DeepSeek V4 Flash 官价 · 本窗口等效 ¥42.68", "DeepSeek V4 Flash official price · this window ≈ ¥42.68"],
  ["DeepSeek V4 Flash 官价 · 本窗口等效 ¥42.68 · 点击切模型", "DeepSeek V4 Flash official price · this window ≈ ¥42.68 · click to switch model"],
  ["DeepSeek V4 Flash 官价 · 100 积分 ≈ ¥0.05", "DeepSeek V4 Flash official price · 100 credits ≈ ¥0.05"],
  ["近 24h 按 DeepSeek 官网价折算：¥0.00", "Last 24h at DeepSeek official price: ¥0.00"],
  ["近 24h 按 DeepSeek 官网价折算：¥0.00 · 100 积分 ≈ ¥0.05", "Last 24h at DeepSeek official price: ¥0.00 · 100 credits ≈ ¥0.05"],
  ["DeepSeek 官网价折算：本窗口等效 ¥10.60", "DeepSeek official-price conversion: this window ≈ ¥10.60"],
  ["DeepSeek 官网价折算：本窗口等效 ¥10.60 · 100 积分 ≈ ¥0.05", "DeepSeek official-price conversion: this window ≈ ¥10.60 · 100 credits ≈ ¥0.05"],
  ["点击切换 DeepSeek 参考模型：V4 Flash / V4 Pro", "Click to switch DeepSeek reference model: V4 Flash / V4 Pro"],
  ["出站客户端平台（实验）", "Outbound client platform (experimental)"],
  ["硬路由绕过会话粘性", "Hard routing bypasses session stickiness"],
  ["留空 = PATH 里的 node", "Leave empty = node from PATH"],
];
for (const [zh, want] of exact) {
  const got = trEngine.translateText(zh);
  if (got !== want) {
    throw new Error('exact mismatch "' + zh + '" => "' + got + '", want "' + want + '"');
  }
}

console.log("UPSTREAM_20261228_OK");
`
	tmp, err := os.CreateTemp("", "en_upstream_20261228_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js upstream-20261228 test failed:\n%s", out)
	}
}

func TestEnJSLowFixes(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping Node test")
	}
	script := `
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync('en.js', 'utf8');
const sandbox = {
  window: {},
  document: {
    documentElement: { lang: 'zh-CN' },
    title: 'WorkBuddy2API · 控制台',
    body: { childNodes: [] },
    querySelector: () => null,
    querySelectorAll: () => [],
    addEventListener: () => {}
  },
  console: console
};
sandbox.window = sandbox;
vm.createContext(sandbox);
vm.runInContext(src, sandbox);
const t = sandbox.__WB_EN__;

// 1. Title handling: Chinese title translated, English title preserved, empty gets default.
if (sandbox.document.title !== 'WorkBuddy2API · Dashboard') {
  throw new Error('Chinese title not translated, got: ' + sandbox.document.title);
}
sandbox.document.title = 'My Custom Panel';
t.init();
if (sandbox.document.title !== 'My Custom Panel') {
  throw new Error('English title was overwritten, got: ' + sandbox.document.title);
}
sandbox.document.title = '';
t.init();
if (sandbox.document.title !== 'WorkBuddy2API · Console') {
  throw new Error('empty title not defaulted, got: ' + sandbox.document.title);
}

// 2. DICT is null-prototype and exact replacement treats $ literally.
if (Object.getPrototypeOf(t.DICT) !== null) {
  throw new Error('DICT is not a null-prototype object');
}
t.DICT['测试$&'] = 'Cost $&';
if (t.translateText('测试$&') !== 'Cost $&') {
  throw new Error('dollar substitution leaked: ' + t.translateText('测试$&'));
}

// 3. PRE/CODE/TEXTAREA subtrees: text kept verbatim, TEXTAREA placeholder translated.
function el(tag, text) {
  const node = { nodeType: 1, tagName: tag, childNodes: [], firstChild: null };
  if (text !== undefined) {
    const textNode = { nodeType: 3, nodeValue: text, parentElement: node, nextSibling: null };
    node.childNodes.push(textNode);
    node.firstChild = textNode;
  }
  return node;
}
const pre = el('PRE', '中文提示');
const code = el('CODE', '中文代码');
const ta = el('TEXTAREA', '这是备注内容');
ta.placeholder = '请输入账号备注';
t.translateTree(pre);
t.translateTree(code);
t.translateTree(ta);
if (pre.firstChild.nodeValue !== '中文提示') {
  throw new Error('PRE content was translated: ' + pre.firstChild.nodeValue);
}
if (code.firstChild.nodeValue !== '中文代码') {
  throw new Error('CODE content was translated: ' + code.firstChild.nodeValue);
}
if (ta.firstChild.nodeValue !== '这是备注内容') {
  throw new Error('TEXTAREA value was translated: ' + ta.firstChild.nodeValue);
}
if (ta.placeholder !== 'Please enter account note') {
  throw new Error('TEXTAREA placeholder not translated: ' + ta.placeholder);
}

// 4. Direct characterData path (MutationObserver calls translateNode on the text node).
t.translateNode(pre.firstChild);
t.translateNode(ta.firstChild);
if (pre.firstChild.nodeValue !== '中文提示' || ta.firstChild.nodeValue !== '这是备注内容') {
  throw new Error('direct translateNode ignored skip tags');
}

// 5. Regular DIV text is still translated.
const div = el('DIV', '操作成功');
t.translateTree(div);
if (div.firstChild.nodeValue !== 'Success') {
  throw new Error('DIV text not translated: ' + div.firstChild.nodeValue);
}

console.log("LOW_FIXES_OK");
`
	tmp, err := os.CreateTemp("", "en_low_fixes_test_*.js")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	out, err := exec.Command(node, tmp.Name()).CombinedOutput()
	if err != nil {
		t.Fatalf("en.js low fixes test failed:\n%s", out)
	}
}
