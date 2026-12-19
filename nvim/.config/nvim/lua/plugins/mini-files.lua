return {
  "nvim-mini/mini.files",
  version = false,
  keys = {
    {
      "-",
      function()
        require("mini.files").open(vim.api.nvim_buf_get_name(0), true)
      end,
      desc = "Open mini.files (Directory of Current File)",
    },
  },
  config = function()
    local mini_files = require("mini.files")

    local function apply_highlights()
      local normal = vim.api.nvim_get_hl(0, { name = "Normal", link = false })
      local comment = vim.api.nvim_get_hl(0, { name = "Comment", link = false })
      vim.api.nvim_set_hl(0, "MiniFilesNormal", { fg = normal.fg, bg = "NONE" })
      vim.api.nvim_set_hl(0, "MiniFilesBorder", { fg = comment.fg, bg = "NONE" })
      vim.api.nvim_set_hl(0, "MiniFilesTitle", { fg = comment.fg, bg = "NONE" })
      vim.api.nvim_set_hl(0, "MiniFilesTitleFocused", {
        fg = normal.fg,
        bg = "NONE",
        bold = true,
      })
      vim.api.nvim_set_hl(0, "MiniFilesDirectory", {
        fg = normal.fg,
        bg = "NONE",
        bold = true,
      })
      vim.api.nvim_set_hl(0, "MiniFilesFile", { fg = normal.fg, bg = "NONE" })
      vim.api.nvim_set_hl(0, "MiniFilesCursorLine", { link = "CursorLine" })
    end

    mini_files.setup({
      content = {
        prefix = function(fs_entry)
          local icon = mini_files.default_prefix(fs_entry)
          local hl = fs_entry.fs_type == "directory" and "MiniFilesDirectory" or "Comment"
          return icon, hl
        end,
      },
      windows = {
        max_number = 3,
        preview = true,
        width_focus = 32,
        width_nofocus = 20,
        width_preview = 60,
      },
    })

    apply_highlights()

    local group = vim.api.nvim_create_augroup("mini_files_monochrome", { clear = true })
    vim.api.nvim_create_autocmd("ColorScheme", {
      group = group,
      callback = apply_highlights,
    })
    vim.api.nvim_create_autocmd("User", {
      group = group,
      pattern = "MiniFilesWindowOpen",
      callback = function(args)
        local win_id = args.data.win_id
        local config = vim.api.nvim_win_get_config(win_id)
        config.border = "single"
        config.title_pos = "left"
        vim.api.nvim_win_set_config(win_id, config)
        vim.wo[win_id].winbar = ""
        vim.wo[win_id].signcolumn = "no"
        vim.wo[win_id].foldcolumn = "0"
      end,
    })
  end,
}
