return {
    "MeanderingProgrammer/render-markdown.nvim",
    config = function()
        require('render-markdown').setup({
            -- Enable the plugin by default
            enabled = true,

            -- Specify file types to render
            file_types = { 'markdown', 'quarto' },

            -- Completions 
            completions = { lsp = { enabled = true }},

            -- Set render modes (normal and command mode)
            render_modes = { 'n', 'c' },

            -- Enable anti-conceal feature
            anti_conceal = { enabled = true },

            -- Don't hide HTML comments (used by Comment.nvim for markdown)
            html = {
                comment = {
                    conceal = false,
                },
            },

            -- Set maximum file size to render (in MB)
            max_file_size = 10.0,

            -- Set debounce time for rendering (in milliseconds)
            debounce = 100,

            -- Mimics Obsidian inline highlights when content is surrounded by double equals
            inline_highlight = {
              enabled = true,
              render_modes = false,
              highlight = 'RenderMarkdownInlineHighlight',
            },

            -- Callouts 
            callout = {
                      note      = { raw = '[!NOTE]',      rendered = '󰋽 Note',      highlight = 'RenderMarkdownInfo',    category = 'github'   },
                      tip       = { raw = '[!TIP]',       rendered = '󰌶 Tip',       highlight = 'RenderMarkdownSuccess', category = 'github'   },
                      important = { raw = '[!IMPORTANT]', rendered = '󰅾 Important', highlight = 'RenderMarkdownHint',    category = 'github'   },
                      warning   = { raw = '[!WARNING]',   rendered = '󰀪 Warning',   highlight = 'RenderMarkdownWarn',    category = 'github'   },
                      caution   = { raw = '[!CAUTION]',   rendered = '󰳦 Caution',   highlight = 'RenderMarkdownError',   category = 'github'   },

            },

            -- Bullet point configuration
            bullet = {
                icons = { '●', '○', '◆', '◇' },
                left_pad = 0,
                right_pad = 1,
            },

            -- Use default window options
            win_options = {
                conceallevel = {
                    default = vim.api.nvim_get_option_value('conceallevel', {}),
                    rendered = 3,
                },
                concealcursor = {
                    default = vim.api.nvim_get_option_value('concealcursor', {}),
                    rendered = '',
                },
            },
        })
    end,
}




