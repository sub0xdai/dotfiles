local function apply_highlights()
  local normal = vim.api.nvim_get_hl(0, { name = "Normal", link = false })
  local comment = vim.api.nvim_get_hl(0, { name = "Comment", link = false })
  local visual = vim.api.nvim_get_hl(0, { name = "Visual", link = false })
  local pmenu = vim.api.nvim_get_hl(0, { name = "Pmenu", link = false })
  local pmenu_sel = vim.api.nvim_get_hl(0, { name = "PmenuSel", link = false })
  local cursorline = vim.api.nvim_get_hl(0, { name = "CursorLine", link = false })

  local fallback_bg = vim.o.background == "light" and "#f5f5f5" or "#101010"
  local bg = pmenu.bg or normal.bg or fallback_bg
  local fg = normal.fg
  local border = comment.fg
  local sel_distinct = pmenu_sel.bg and pmenu_sel.bg ~= cursorline.bg
  local sel_bg = sel_distinct and pmenu_sel.bg or visual.bg
  local sel_fg = sel_distinct and (pmenu_sel.fg or fg) or (visual.fg or fg)

  vim.api.nvim_set_hl(0, "BlinkCmpMenu", { bg = bg, fg = fg })
  vim.api.nvim_set_hl(0, "BlinkCmpMenuBorder", { bg = bg, fg = border })
  vim.api.nvim_set_hl(0, "BlinkCmpMenuSelection", { bg = sel_bg, fg = sel_fg, bold = true })
  vim.api.nvim_set_hl(0, "BlinkCmpDoc", { bg = bg, fg = fg })
  vim.api.nvim_set_hl(0, "BlinkCmpDocBorder", { bg = bg, fg = border })
  vim.api.nvim_set_hl(0, "BlinkCmpSignatureHelp", { bg = bg, fg = fg })
  vim.api.nvim_set_hl(0, "BlinkCmpSignatureHelpBorder", { bg = bg, fg = border })
end

return {
  {
    "saghen/blink.cmp",
    version = "*",
    event = "InsertEnter",
    dependencies = {
      "L3MON4D3/LuaSnip",
    },
    opts = {
      keymap = {
        preset = "default",
        ["<C-j>"] = { "select_next", "snippet_forward", "fallback" },
        ["<C-k>"] = { "select_prev", "snippet_backward", "fallback" },
      },

      snippets = {
        preset = "luasnip",
      },

      appearance = {
        nerd_font_variant = "mono",
      },

      completion = {
        documentation = {
          auto_show = true,
          auto_show_delay_ms = 200,
          window = {
            border = "single",
          },
        },

        ghost_text = {
          enabled = false,
        },

        menu = {
          border = "single",
          scrollbar = false,
          draw = {
            treesitter = { "lsp" },
            columns = {
              { "kind_icon" },
              { "label", "label_description", gap = 1 },
              { "kind" },
            },
          },
        },
      },

      signature = {
        enabled = true,
        window = {
          border = "single",
        },
      },

      sources = {
        default = { "lsp", "snippets", "path", "buffer" },
        min_keyword_length = 3,
        per_filetype = {
          sql = { "lsp", "buffer", "snippets" },
          markdown = { "lsp", "buffer", "path", "snippets" },
          lua = { "lsp", "path", "snippets", "buffer" },
        },
        providers = {
          lsp = {
            name = "LSP",
            module = "blink.cmp.sources.lsp",
            score_offset = 100,
          },
          path = {
            name = "Path",
            module = "blink.cmp.sources.path",
            score_offset = 10,
            opts = {
              trailing_slash = false,
              label_trailing_slash = true,
              show_hidden_files_by_default = true,
            },
          },
          snippets = {
            name = "Snippets",
            module = "blink.cmp.sources.snippets",
            score_offset = 50,
            min_keyword_length = 2,
          },
          buffer = {
            name = "Buffer",
            module = "blink.cmp.sources.buffer",
            score_offset = -10,
          },
        },
      },

      fuzzy = {
        implementation = "prefer_rust_with_warning",
        prebuilt_binaries = {
          download = true,
        },
      },
    },
    config = function(_, opts)
      require("blink.cmp").setup(opts)
      apply_highlights()
      local group = vim.api.nvim_create_augroup("blink_cmp_highlights", { clear = true })
      vim.api.nvim_create_autocmd("ColorScheme", {
        group = group,
        callback = apply_highlights,
      })
    end,
  },
}
