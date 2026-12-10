return {
  "lervag/vimtex",
  lazy = false,
  init = function()
    vim.g.vimtex_view_method = "sioyek"
    vim.g.vimtex_compiler_method = "tectonic"
    vim.g.vimtex_quickfix_mode = 0
  end,
}

