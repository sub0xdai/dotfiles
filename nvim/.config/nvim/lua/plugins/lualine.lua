return {
  "nvim-lualine/lualine.nvim",
  config = function()
    local koda_theme = {
      normal = {
        a = { fg = "#101010", bg = "#9c8856", gui = "bold" },
        b = { fg = "#b0b0b0", bg = "NONE" },
        c = { fg = "#777777", bg = "NONE" },
      },
      insert = {
        a = { fg = "#101010", bg = "#ffffff", gui = "bold" },
        b = { fg = "#b0b0b0", bg = "NONE" },
        c = { fg = "#777777", bg = "NONE" },
      },
      visual = {
        a = { fg = "#101010", bg = "#b0b0b0", gui = "bold" },
        b = { fg = "#b0b0b0", bg = "NONE" },
        c = { fg = "#777777", bg = "NONE" },
      },
      replace = {
        a = { fg = "#101010", bg = "#ff7676", gui = "bold" },
        b = { fg = "#b0b0b0", bg = "NONE" },
        c = { fg = "#777777", bg = "NONE" },
      },
      command = {
        a = { fg = "#ffffff", bg = "#474747", gui = "bold" },
        b = { fg = "#b0b0b0", bg = "NONE" },
        c = { fg = "#777777", bg = "NONE" },
      },
      inactive = {
        a = { fg = "#50585d", bg = "NONE" },
        b = { fg = "#50585d", bg = "NONE" },
        c = { fg = "#50585d", bg = "NONE" },
      },
    }

    require("lualine").setup({
      options = {
        icons_enabled = true,
        theme = koda_theme,
        component_separators = { left = "", right = "" },
        section_separators = { left = "", right = "" },
        globalstatus = true,
      },
      extensions = {
        "fugitive",
        "quickfix",
        "man",
        "mason",
      },
    })
  end,
}


