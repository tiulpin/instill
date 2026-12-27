package instill

import "slices"

type agent struct {
	name, displayName string
	skillsDir         string
	globalDir         string
	detectDirs        []string
	runtimeEnvs       []string
}

func e(envs ...string) []string { return envs }

var agents = [...]agent{
	{"adal", "AdaL", ".adal/skills", "~/.adal/skills", d("~/.adal"), nil},
	{"aider-desk", "AiderDesk", ".aider-desk/skills", "~/.aider-desk/skills", d("~/.aider-desk"), nil},
	{"amp", "Amp", ".agents/skills", "~/.agents/skills", d("$XDG_CONFIG_HOME/amp"), e("AGENT")},
	{"antigravity", "Antigravity", ".agents/skills", "~/.gemini/config/skills", d("~/.gemini/antigravity", "~/.gemini/antigravity-ide", "~/.gemini/config/skills", "~/.gemini/config/config.json"), e("ANTIGRAVITY_AGENT")},
	{"antigravity-cli", "Antigravity CLI", ".agents/skills", "~/.agents/skills", d("~/.gemini/antigravity-cli"), nil},
	{"astrbot", "AstrBot", "data/skills", "~/.astrbot/data/skills", d("$ASTRBOT_ROOT", "astrbot", "data/plugins", "~/.astrbot"), nil},
	{"augment", "Augment", ".agents/skills", "~/.agents/skills", d("~/.augment"), e("AUGMENT_AGENT")},
	{"autohand-code", "Autohand Code CLI", ".agents/skills", "~/.agents/skills", d("$AUTOHAND_HOME"), nil},
	{"bob", "IBM Bob", ".bob/skills", "~/.bob/skills", d("~/.bob"), nil},
	{"claude-code", "Claude Code", ".claude/skills", "$CLAUDE_CONFIG_DIR/skills", d("$CLAUDE_CONFIG_DIR"), e("CLAUDECODE", "CLAUDE_CODE")},
	{"cline", "Cline", ".agents/skills", "~/.agents/skills", d("~/.cline"), e("CLINE_ACTIVE")},
	{"codearts-agent", "CodeArts Agent", ".codeartsdoer/skills", "~/.codeartsdoer/skills", d("~/.codeartsdoer"), nil},
	{"codebuddy", "CodeBuddy", ".codebuddy/skills", "~/.codebuddy/skills", d(".codebuddy", "~/.codebuddy"), nil},
	{"codemaker", "Codemaker", ".codemaker/skills", "~/.codemaker/skills", d("~/.codemaker"), nil},
	{"codestudio", "Code Studio", ".agents/skills", "~/.agents/skills", d("~/.codestudio"), nil},
	{"codex", "Codex", ".agents/skills", "~/.agents/skills", d("$CODEX_HOME", "/etc/codex"), e("CODEX_SANDBOX", "CODEX_CI", "CODEX_THREAD_ID")},
	{"command-code", "Command Code", ".agents/skills", "~/.agents/skills", d("~/.commandcode"), nil},
	{"continue", "Continue", ".continue/skills", "~/.continue/skills", d(".continue", "~/.continue"), nil},
	{"cortex", "Cortex Code", ".agents/skills", "~/.snowflake/cortex/skills", d("~/.snowflake/cortex"), nil},
	{"crush", "Crush", ".agents/skills", "~/.agents/skills", d("~/.config/crush"), nil},
	{"cursor", "Cursor", ".agents/skills", "~/.agents/skills", d("~/.cursor"), e("CURSOR_AGENT")},
	{"deepagents", "Deep Agents", ".agents/skills", "~/.agents/skills", d("~/.deepagents"), nil},
	{"devin", "Devin for Terminal", ".agents/skills", "~/.agents/skills", d("$XDG_CONFIG_HOME/devin"), nil},
	{"dexto", "Dexto", ".agents/skills", "~/.agents/skills", d("~/.dexto"), nil},
	{"droid", "Droid", ".agents/skills", "~/.agents/skills", d("~/.factory"), nil},
	{"eve", "Eve", "agent/skills", "", nil, nil},
	{"firebender", "Firebender", ".agents/skills", "~/.agents/skills", d("~/.firebender"), nil},
	{"forgecode", "ForgeCode", ".forge/skills", "~/.agents/skills", d("~/.forge"), nil},
	{"fx", "fx", ".agents/skills", "~/.agents/skills", d("~/.fx"), nil},
	{"gemini-cli", "Gemini CLI", ".agents/skills", "~/.agents/skills", d("~/.gemini"), e("GEMINI_CLI")},
	{"github-copilot", "GitHub Copilot", ".agents/skills", "~/.agents/skills", d("~/.copilot"), e("COPILOT_CLI", "COPILOT_AGENT_SESSION_ID")},
	{"goose", "Goose", ".agents/skills", "~/.agents/skills", d("$XDG_CONFIG_HOME/goose"), e("GOOSE_TERMINAL")},
	{"grok", "Grok Build", ".agents/skills", "~/.agents/skills", d("$GROK_HOME"), nil},
	{"hermes-agent", "Hermes Agent", ".agents/skills", "$HERMES_HOME/skills", d("$HERMES_HOME"), nil},
	{"inference-sh", "inference.sh", ".inferencesh/skills", "~/.inferencesh/skills", d("~/.inferencesh"), nil},
	{"jazz", "Jazz", ".jazz/skills", "~/.agents/skills", d("~/.jazz", ".jazz"), nil},
	{"junie", "Junie", ".agents/skills", "~/.agents/skills", d("~/.junie"), e("JUNIE")},
	{"kilo", "Kilo Code", ".agents/skills", "~/.agents/skills", d("~/.kilo", "~/.kilocode"), nil},
	{"kimchi", "Kimchi", ".agents/skills", "~/.agents/skills", d("~/.config/kimchi"), nil},
	{"kimi-code-cli", "Kimi Code CLI", ".agents/skills", "~/.agents/skills", d("~/.kimi-code", "~/.kimi"), nil},
	{"kiro-cli", "Kiro CLI", ".agents/skills", "~/.agents/skills", d("~/.kiro"), e("KIRO")},
	{"kode", "Kode", ".kode/skills", "~/.kode/skills", d("~/.kode"), nil},
	{"lingma", "Lingma", ".lingma/skills", "~/.lingma/skills", d("~/.lingma"), nil},
	{"loaf", "Loaf", ".agents/skills", "~/.agents/skills", d("~/.loaf"), nil},
	{"mcpjam", "MCPJam", ".agents/skills", "~/.agents/skills", d("~/.mcpjam"), nil},
	{"minimax-code", "MiniMax Code", ".agents/skills", "~/.agents/skills", d("~/.minimax", "/Applications/MiniMax Code.app"), nil},
	{"mistral-vibe", "Mistral Vibe", ".agents/skills", "~/.agents/skills", d("$VIBE_HOME"), nil},
	{"moxby", "Moxby", ".moxby/skills", "~/.moxby/skills", d("~/.moxby"), nil},
	{"mux", "Mux", ".agents/skills", "~/.agents/skills", d("~/.mux"), nil},
	{"neovate", "Neovate", ".neovate/skills", "~/.neovate/skills", d("~/.neovate"), nil},
	{"ona", "Ona", ".agents/skills", "~/.ona/skills", d("~/.ona"), nil},
	{"openclaw", "OpenClaw", ".agents/skills", "~/.openclaw/skills", d("~/.openclaw", "~/.clawdbot", "~/.moltbot"), e("OPENCLAW_SHELL")},
	{"opencode", "OpenCode", ".agents/skills", "~/.agents/skills", d("$XDG_CONFIG_HOME/opencode"), e("OPENCODE_CLIENT", "OPENCODE")},
	{"openhands", "OpenHands", ".agents/skills", "~/.agents/skills", d("~/.openhands"), nil},
	{"pi", "Pi", ".agents/skills", "~/.agents/skills", d("~/.pi/agent"), nil},
	{"pochi", "Pochi", ".agents/skills", "~/.agents/skills", d("~/.pochi"), nil},
	{"posit-assistant", "Posit Assistant", ".agents/skills", "~/.agents/skills", d("~/.posit/assistant", "~/.positai"), nil},
	{"promptscript", "PromptScript", ".agents/skills", "", d(".promptscript", "promptscript.yaml"), nil},
	{"qoder", "Qoder", ".agents/skills", "~/.agents/skills", d("~/.qoder"), nil},
	{"qoder-cn", "Qoder CN", ".agents/skills", "~/.agents/skills", d("~/.qoder-cn"), nil},
	{"qwen-code", "Qwen Code", ".agents/skills", "~/.agents/skills", d("$QWEN_HOME", "~/.qwen"), nil},
	{"reasonix", "Reasonix", ".agents/skills", "~/.agents/skills", d("$REASONIX_HOME"), nil},
	{"replit", "Replit", ".agents/skills", "", d(".replit"), e("REPL_ID")},
	{"roo", "Roo Code", ".agents/skills", "~/.agents/skills", d("~/.roo"), e("ROO_ACTIVE")},
	{"rovodev", "Rovo Dev", ".agents/skills", "~/.agents/skills", d("~/.rovo", "~/.rovodev"), nil},
	{"sarvam-code", "Sarvam Code", ".agents/skills", "~/.agents/skills", d("$SARVAM_HOME"), nil},
	{"tabnine-cli", "Tabnine CLI", ".agents/skills", "~/.agents/skills", d("~/.tabnine"), nil},
	{"terramind", "Terramind", ".terramind/skills", "~/.terramind/skills", d("~/.terramind"), nil},
	{"tinycloud", "Tinycloud", ".tinycloud/skills", "~/.tinycloud/skills", d("~/.tinycloud"), nil},
	{"trae", "Trae", ".trae/skills", "~/.trae/skills", d("~/.trae"), e("TRAE_AI_SHELL_ID")},
	{"trae-cn", "Trae CN", ".trae/skills", "~/.trae-cn/skills", d("~/.trae-cn"), e("TRAE_AI_SHELL_ID")},
	{"warp", "Warp", ".agents/skills", "~/.agents/skills", d("~/.warp"), nil},
	{"windsurf", "Windsurf", ".agents/skills", "~/.agents/skills", d("~/.codeium/windsurf"), nil},
	{"zcode", "ZCode", ".agents/skills", "~/.agents/skills", d("~/.zcode", "/Applications/ZCode.app"), nil},
	{"zed", "Zed", ".agents/skills", "~/.agents/skills", d("$XDG_CONFIG_HOME/zed", "$APPDATA/Zed", "$FLATPAK_XDG_CONFIG_HOME/zed"), nil},
	{"zencoder", "Zencoder", ".agents/skills", "~/.agents/skills", d("~/.zencoder"), nil},
	{"zenflow", "Zenflow", ".agents/skills", "~/.agents/skills", d("~/.zencoder"), nil},
}

func d(dirs ...string) []string { return dirs }

var agentIndex = func() map[string]*agent {
	m := make(map[string]*agent, len(agents))
	for i := range agents {
		m[agents[i].name] = &agents[i]
	}
	return m
}()

// commandsDirs maps agent names to [project, global] command directories.
// Only agents with dedicated command file support need entries here.
var commandsDirs = map[string][2]string{
	"claude-code": {".claude/commands", "$CLAUDE_CONFIG_DIR/commands"},
}

// subagentsDirs maps agent names to [project, global] subagent directories.
var subagentsDirs = map[string][2]string{
	"claude-code": {".claude/agents", "$CLAUDE_CONFIG_DIR/agents"},
}

// AgentNames returns all known agent names in sorted order.
func AgentNames() []string {
	names := make([]string, len(agents))
	for i := range agents {
		names[i] = agents[i].name
	}
	slices.Sort(names)
	return names
}
