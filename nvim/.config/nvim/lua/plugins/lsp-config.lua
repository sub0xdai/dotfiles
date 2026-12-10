return {
	{
		"williamboman/mason.nvim",
		config = function()
			require("mason").setup({
				PATH = "prepend",
			})
		end,
	},
	{
		name = "native-lsp",
		dir = vim.fn.stdpath("config"),
		dependencies = { "williamboman/mason.nvim", "saghen/blink.cmp" },
		config = function()
			local function get_python_path()
				local venv_path = os.getenv("VIRTUAL_ENV")
				if venv_path then
					return venv_path .. "/bin/python3"
				end
				return "/usr/bin/python3"
			end

			vim.lsp.config("*", {
				root_markers = { ".git" },
				capabilities = require("blink.cmp").get_lsp_capabilities(),
			})

			vim.keymap.set("n", "gd", vim.lsp.buf.definition, { desc = "Goto Definition" })

			vim.lsp.config("bashls", {
				cmd = { "bash-language-server", "start" },
				filetypes = { "sh", "bash" },
			})

			vim.lsp.config("lua_ls", {
				cmd = { "lua-language-server" },
				filetypes = { "lua" },
				settings = { Lua = { telemetry = { enable = false } } },
			})

			vim.lsp.config("gopls", {
				cmd = { "gopls" },
				filetypes = { "go", "gomod", "gowork", "gotmpl" },
			})

			vim.lsp.config("clangd", {
				cmd = {
					"clangd",
					"--background-index",
					"--pch-storage=memory",
					"--all-scopes-completion",
					"--pretty",
					"--header-insertion=never",
					"-j=4",
					"--inlay-hints",
					"--header-insertion-decorators",
					"--completion-style=detailed",
				},
				filetypes = { "c", "cpp", "objc", "objcpp" },
				root_markers = {
					"compile_commands.json",
					"compile_flags.txt",
					".clangd",
					".git",
				},
				single_file_support = true,
			})

			vim.lsp.config("pylsp", {
				cmd = { "pylsp" },
				filetypes = { "python" },
				settings = { python = { pythonPath = get_python_path() } },
			})

			vim.lsp.config("ts_ls", {
				cmd = { "typescript-language-server", "--stdio" },
				filetypes = {
					"javascript",
					"javascriptreact",
					"typescript",
					"typescriptreact",
				},
			})

			vim.lsp.config("biome", {
				cmd = { "biome", "lsp-proxy" },
				filetypes = {
					"javascript",
					"javascriptreact",
					"typescript",
					"typescriptreact",
					"json",
					"jsonc",
					"css",
				},
				root_markers = { "biome.json", "biome.jsonc" },
			})

			vim.lsp.config("html", {
				cmd = { "vscode-html-language-server", "--stdio" },
				filetypes = {
					"html",
					"templ",
					"php",
					"css",
					"javascriptreact",
					"typescriptreact",
					"javascript",
					"typescript",
				},
			})

			vim.lsp.config("cssls", {
				cmd = { "vscode-css-language-server", "--stdio" },
				filetypes = { "css", "scss", "less" },
			})

			vim.lsp.config("htmx", {
				cmd = { "htmx-lsp" },
				filetypes = { "html", "templ" },
			})

			vim.lsp.config("emmet_language_server", {
				cmd = { "emmet-language-server", "--stdio" },
				filetypes = {
					"html",
					"templ",
					"css",
					"svelte",
					"php",
					"javascriptreact",
					"typescriptreact",
					"javascript",
					"typescript",
					"markdown",
				},
			})

			vim.lsp.config("tailwindcss", {
				cmd = { "tailwindcss-language-server", "--stdio" },
				filetypes = {
					"html",
					"templ",
					"css",
					"svelte",
					"javascriptreact",
					"typescriptreact",
					"javascript",
					"typescript",
				},
				root_markers = {
					"tailwind.config.js",
					"tailwind.config.cjs",
					"tailwind.config.mjs",
					"tailwind.config.ts",
					"postcss.config.js",
					"postcss.config.cjs",
					"postcss.config.mjs",
					"postcss.config.ts",
					"package.json",
					"node_modules",
					".git",
				},
			})

			vim.lsp.config("templ", {
				cmd = { "templ", "lsp" },
				filetypes = { "templ" },
			})

			vim.lsp.config("jsonls", {
				cmd = { "vscode-json-language-server", "--stdio" },
				filetypes = { "json", "jsonc" },
			})

			vim.lsp.config("yamlls", {
				cmd = { "yaml-language-server", "--stdio" },
				filetypes = { "yaml", "yaml.docker-compose" },
			})

			vim.lsp.config("sqlls", {
				cmd = { "sql-language-server", "up", "--method", "stdio" },
				filetypes = { "sql", "mysql" },
			})

			vim.lsp.config("prismals", {
				cmd = { "prisma-language-server", "--stdio" },
				filetypes = { "prisma" },
			})

			vim.lsp.config("intelephense", {
				cmd = { "intelephense", "--stdio" },
				filetypes = { "php" },
			})

			vim.lsp.config("zls", {
				cmd = { "zls" },
				filetypes = { "zig", "zir" },
			})

			vim.lsp.config("hls", {
				cmd = { "haskell-language-server-wrapper", "--lsp" },
				filetypes = { "haskell", "lhaskell" },
				single_file_support = true,
			})

			vim.lsp.config("texlab", {
				cmd = { "texlab" },
				filetypes = { "tex", "plaintex", "bib" },
			})

			vim.lsp.config("wgsl_analyzer", {
				cmd = { "wgsl_analyzer" },
				filetypes = { "wgsl" },
			})

			vim.lsp.config("gleam", {
				cmd = { "gleam", "lsp" },
				filetypes = { "gleam" },
			})

			vim.lsp.config("nim_langserver", {
				cmd = { "nimlangserver" },
				filetypes = { "nim" },
			})

			vim.lsp.config("svelte", {
				cmd = { "svelteserver", "--stdio" },
				filetypes = { "svelte" },
			})

			vim.lsp.config("ols", {
				cmd = { "ols" },
				filetypes = { "odin" },
				single_file_support = true,
			})

			vim.lsp.config("tinymist", {
				cmd = { "tinymist" },
				filetypes = { "typst" },
				single_file_support = true,
			})

			vim.lsp.config("markdown_oxide", {
				cmd = { "markdown-oxide" },
				filetypes = { "markdown" },
				root_markers = { ".obsidian", ".git", ".moxide.toml" },
				capabilities = {
					workspace = {
						didChangeWatchedFiles = { dynamicRegistration = true },
					},
				},
				on_attach = function(client, bufnr)
					vim.api.nvim_create_user_command("Daily", function(args)
						vim.lsp.buf.execute_command({
							command = "jump",
							arguments = { args.args },
						})
					end, { desc = "Open daily note", nargs = "*" })

					if client.server_capabilities.codeLensProvider then
						vim.lsp.codelens.enable(true, { bufnr = bufnr })
					end
				end,
			})

			vim.lsp.enable({
				"tinymist",
				"bashls",
				"lua_ls",
				"gopls",
				"clangd",
				"pylsp",
				"ts_ls",
				"biome",
				"html",
				"cssls",
				"htmx",
				"emmet_language_server",
				"tailwindcss",
				"templ",
				"jsonls",
				"yamlls",
				"sqlls",
				"prismals",
				"intelephense",
				"zls",
				"hls",
				"texlab",
				"wgsl_analyzer",
				"gleam",
				"nim_langserver",
				"ols",
				"svelte",
				"markdown_oxide",
			})
		end,
	},
}
