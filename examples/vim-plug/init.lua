-- a minimal example config for setting up neovim with helm-ls and yamlls using the plugin manager vim-plug
-- does not cover syntax highlighting, see ../nvim/init.lua for that
-- test it with: nvim -u init.lua
-- make sure to follow the vim-plug installation instructions: https://github.com/junegunn/vim-plug

local Plug = vim.fn["plug#"]

-- install required plugins
vim.call("plug#begin")

Plug("https://github.com/neovim/nvim-lspconfig")
Plug("https://github.com/qvalentin/helm-ls.nvim")

vim.call("plug#end")

-- setup helm-ls.nvim
require("helm-ls").setup({
	conceal_templates = {
		-- enable the replacement of templates with virtual text of their current values
		enabled = false, -- tree-sitter must be setup for this feature
	},
	indent_hints = {
		-- enable hints for indent and nindent functions
		enabled = false, -- tree-sitter must be setup for this feature
	},
})

local lspconfig = vim.lsp.config
local helm_ls_settings = {
	yamlls = {
		path = "yaml-language-server",
	},
}

-- setup helm-ls
lspconfig("helm_ls", {
	settings = {
		["helm-ls"] = helm_ls_settings,
	},
})
vim.lsp.enable("helm_ls")

local function set_helm_values_file(values_file)
	local trimmed = vim.trim(values_file or "")
	if trimmed == "" then
		vim.notify("Usage: :HelmEnvironmentFile <filename>", vim.log.levels.ERROR)
		return
	end

	helm_ls_settings.valuesFiles = helm_ls_settings.valuesFiles or {}
	helm_ls_settings.valuesFiles.mainValuesFile = trimmed

	for _, client in ipairs(vim.lsp.get_clients({ name = "helm_ls" })) do
		client.config.settings = client.config.settings or {}
		client.config.settings["helm-ls"] = helm_ls_settings
		client.notify("workspace/didChangeConfiguration", {
			settings = {
				["helm-ls"] = helm_ls_settings,
			},
		})
	end

	vim.notify(string.format("helm-ls values file set to '%s'", helm_ls_settings.valuesFiles.mainValuesFile))
end

local function set_helm_environment(env)
	local trimmed = vim.trim(env or "")
	if trimmed == "" then
		vim.notify("Usage: :HelmEnvironment <name>", vim.log.levels.ERROR)
		return
	end

	set_helm_values_file(trimmed .. ".yaml")
end

vim.api.nvim_create_user_command("HelmEnvironment", function(opts)
	set_helm_environment(opts.args)
end, {
	nargs = 1,
	complete = function()
		return { "dev", "staging", "prod" }
	end,
	desc = "Set helm-ls environment (updates valuesFiles.mainValuesFile)",
})

vim.api.nvim_create_user_command("HelmEnvironmentFile", function(opts)
	set_helm_values_file(opts.args)
end, {
	nargs = 1,
	complete = "file",
	desc = "Set helm-ls valuesFiles.mainValuesFile directly",
})

-- enable yamlls
vim.lsp.enable("yamlls")
-- optional: configure yamlls options
lspconfig("yamlls", {})
