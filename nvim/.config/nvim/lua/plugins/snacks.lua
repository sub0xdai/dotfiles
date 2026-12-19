return {
  {
    "folke/snacks.nvim",
    priority = 1000,
    lazy = false,
    opts = {
      bigfile = { enabled = true },
      notifier = { enabled = true },
      picker = {
        enabled = true,
        ui_select = true,
        prompt = " › ",
        formatters = {
          file = {
            filename_first = true,
            git_status_hl = false,
          },
        },
        layout = {
          layout = {
            box = "horizontal",
            backdrop = false,
            width = 0.85,
            min_width = 100,
            height = 0.8,
            {
              box = "vertical",
              border = "single",
              title = "{title} {live} {flags}",
              title_pos = "left",
              { win = "input", height = 1, border = "bottom" },
              { win = "list", border = "none" },
            },
            {
              win = "preview",
              title = "{preview}",
              title_pos = "left",
              border = "single",
              width = 0.5,
            },
          },
        },
      },
    },
    config = function(_, opts)
      require("snacks").setup(opts)

      local function apply_highlights()
        local normal = vim.api.nvim_get_hl(0, { name = "Normal", link = false })
        local comment = vim.api.nvim_get_hl(0, { name = "Comment", link = false })
        local fg = normal.fg
        local muted = comment.fg
        vim.api.nvim_set_hl(0, "SnacksPicker", { fg = fg, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerBorder", { fg = muted, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerTitle", { fg = fg, bg = "NONE", bold = true })
        vim.api.nvim_set_hl(0, "SnacksPickerFooter", { fg = muted, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerInputTitle", { fg = fg, bg = "NONE", bold = true })
        vim.api.nvim_set_hl(0, "SnacksPickerPreviewTitle", { fg = muted, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerPrompt", { fg = muted, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerMatch", { fg = fg, bg = "NONE", bold = true })
        vim.api.nvim_set_hl(0, "SnacksPickerDir", { fg = muted, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerDirectory", { fg = fg, bg = "NONE", bold = true })
        vim.api.nvim_set_hl(0, "SnacksPickerFile", { fg = fg, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerTotals", { fg = muted, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerSpecial", { fg = fg, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerToggle", { fg = muted, bg = "NONE" })
        vim.api.nvim_set_hl(0, "SnacksPickerListCursorLine", { link = "CursorLine" })
        vim.api.nvim_set_hl(0, "SnacksPickerPreviewCursorLine", { link = "CursorLine" })
      end

      apply_highlights()

      local group = vim.api.nvim_create_augroup("snacks_picker_monochrome", { clear = true })
      vim.api.nvim_create_autocmd("ColorScheme", {
        group = group,
        callback = apply_highlights,
      })
    end,
    keys = {
      { "<leader><leader>", function() Snacks.picker.smart() end, desc = "Smart Find" },
      { "<leader>ff", function() Snacks.picker.files() end, desc = "Find Files" },
      { "<leader>fg", function() Snacks.picker.grep() end, desc = "Live Grep" },
      {
        "<leader>fw",
        function() Snacks.picker.grep_word() end,
        mode = { "n", "x" },
        desc = "Grep Word",
      },
      { "<leader>of", function() Snacks.picker.recent() end, desc = "Recent" },
      { "<leader>fb", function() Snacks.picker.buffers() end, desc = "Buffers" },
      { "<leader>fz", function() Snacks.picker.lines() end, desc = "Current Buffer" },
      { "<leader>fo", function() Snacks.picker.zoxide() end, desc = "Zoxide" },
      { "<leader>fm", function() Snacks.picker.marks() end, desc = "Marks" },
      { "<leader>gf", function() Snacks.picker.git_files() end, desc = "Git Files" },
      { "<leader>fh", function() Snacks.picker.help() end, desc = "Help" },
      { "<leader>fk", function() Snacks.picker.keymaps() end, desc = "Keymaps" },
      { "<leader>fr", function() Snacks.picker.lsp_references() end, desc = "References" },
      { "<leader>fd", function() Snacks.picker.lsp_symbols() end, desc = "Doc Symbols" },
      {
        "<leader>fs",
        function() Snacks.picker.lsp_workspace_symbols() end,
        desc = "Workspace Symbols",
      },
    },
  },
}
