vim = vim or {}

vim.g.mapleader = " "
vim.g.maplocalleader = " "

vim.opt.swapfile = false
vim.o.completeopt = "menuone,popup,fuzzy,noinsert"
vim.opt.clipboard = 'unnamedplus'
vim.opt.splitbelow = true
vim.opt.splitright = true
vim.opt.splitkeep = "cursor"
vim.opt.exrc = true

vim.lsp.log_level = "OFF"

vim.diagnostic.config({
  virtual_text = true,
  signs = true,
  underline = true,
  update_in_insert = false,
  severity_sort = true,
})

vim.keymap.set("n", "<leader>lx", function()
  local current = vim.diagnostic.config().virtual_text
  vim.diagnostic.config({ virtual_text = not current })
  vim.notify("Diagnostic virtual text: " .. (not current and "ON" or "OFF"))
end, { desc = "Toggle diagnostic virtual text" })

vim.keymap.set('n', '<Esc>', function()
  vim.cmd.nohlsearch()
  local ns = vim.api.nvim_create_namespace('nvim.multicursor')
  vim.api.nvim_buf_clear_namespace(0, ns, 0, -1)
end, { silent = true, desc = 'Clear search highlight and multicursors' })

vim.keymap.set('i', '<C-;>', function()
  local col = vim.api.nvim_win_get_cursor(0)[2]
  local line = vim.api.nvim_get_current_line()
  if line:sub(col + 1, col + 2) == "]]" then
    return "<Right><Right>"
  end
  return "<Right>"
end, { silent = true, expr = true })

vim.keymap.set('n', '<C-n>', '<cmd>vnew<CR>', { noremap = true, silent = true })

vim.keymap.set('n', '<Leader>X', '<cmd>!chmod +x %<CR>', {
  noremap = true,
  silent = true,
  desc = "Make current file executable",
})
vim.keymap.set('n', '<Leader>cfp', '<cmd>let @+ = expand("%:p")<CR>', {
  noremap = true,
  silent = true,
  desc = "Copy full path of current file",
})
vim.keymap.set({ "n", "v" }, "<leader>d", [["_d]])

vim.keymap.set('n', '<leader>db', ':DBUI<CR>', { noremap = true })
vim.keymap.set('n', '<leader>ds', ':DBUIAddConnection<CR>', { noremap = true })
vim.keymap.set('n', '<leader>dt', ':DBUIToggle<CR>', { noremap = true })
vim.keymap.set('n', '<leader>df', ':DBUIFindBuffer<CR>', { noremap = true })
vim.keymap.set('n', '<leader>dr', ':DBUIRenameBuffer<CR>', { noremap = true })
vim.keymap.set('n', '<leader>dl', ':DBUILastQueryInfo<CR>', { noremap = true })
vim.keymap.set('n', '<leader>de', ':DB<CR>', { noremap = true })
vim.keymap.set('n', '<leader>da', ':w !DB<CR>', { noremap = true })
vim.keymap.set("n", "<C-u>", "<C-u>zz")
vim.keymap.set("n", "<C-d>", "<C-d>zz")

vim.keymap.set('n', '<Leader>nf', function()
  vim.ui.input({
    prompt = "Enter new file name: ",
  }, function(input)
    if input then
      vim.cmd('edit ' .. input)
    end
  end)
end, { noremap = true, silent = true, desc = "Create new file" })

vim.keymap.set('n', '[b', ':bprevious<CR>', {
  noremap = true,
  silent = true,
  desc = "Previous buffer",
})
vim.keymap.set('n', ']b', ':bnext<CR>', {
  noremap = true,
  silent = true,
  desc = "Next buffer",
})

vim.opt.showtabline = 0

vim.opt.backspace = { 'indent', 'eol', 'start' }
vim.opt.showcmd = true
vim.opt.autowrite = true
vim.opt.cursorline = true
vim.opt.cursorlineopt = "both"

vim.api.nvim_set_hl(0, "CursorLine", { bg = "#222530" })
vim.api.nvim_set_hl(0, "CursorLineNr", { fg = "#e1e4ea", bold = true })
vim.opt.autoread = true
vim.opt.termguicolors = true
vim.opt.scrolloff = 8
vim.opt.autoindent = true
vim.opt.smartindent = true
vim.opt.breakindent = true
vim.opt.hlsearch = true
vim.opt.path:append({ "**" })
vim.opt.wildignore:append({ "*/node_modules/*" })

vim.keymap.set(
  "n",
  "<S-h>",
  function() Snacks.picker.buffers() end,
  { desc = "Open buffers picker" }
)

vim.keymap.set("n", "-", function()
  require("mini.files").open(vim.api.nvim_buf_get_name(0), true)
end, { desc = "Open mini.files" })

vim.api.nvim_create_autocmd("TextYankPost", {
  desc = "Highlight when yanking",
  group = vim.api.nvim_create_augroup("kickstart-highlight-yank", { clear = true }),
  callback = function()
    (vim.hl.hl_op or vim.hl.on_yank)()
  end,
})

vim.opt.tabstop = 2
vim.opt.shiftwidth = 2
vim.opt.shiftround = true
vim.opt.expandtab = true

vim.api.nvim_create_autocmd("FileType", {
  pattern = "go",
  callback = function()
    vim.opt_local.expandtab = false
    vim.opt_local.tabstop = 3
    vim.opt_local.shiftwidth = 3
  end,
})

vim.api.nvim_create_autocmd("FileType", {
  pattern = "odin",
  callback = function()
    vim.opt_local.expandtab = false
    vim.opt_local.tabstop = 4
    vim.opt_local.shiftwidth = 4
    vim.opt_local.softtabstop = 4
  end,
})

vim.api.nvim_create_autocmd("FileType", {
  pattern = {
    "python",
    "c",
    "cpp",
    "cs",
    "h",
    "hpp",
    "php",
    "rust",
    "xml",
    "dockerfile",
  },
  callback = function()
    vim.opt_local.expandtab = true
    vim.opt_local.tabstop = 4
    vim.opt_local.shiftwidth = 4
  end,
})

vim.opt.backup = false
vim.opt.writebackup = false
local undodir = vim.fn.stdpath("state") .. "/undo"
vim.fn.mkdir(undodir, "p")
vim.opt.undofile = true
vim.opt.undodir = undodir

vim.opt.number = true
vim.opt.relativenumber = true
vim.opt.signcolumn = "yes"
vim.opt.wrap = true
vim.opt.linebreak = true
vim.opt.textwidth = 100
vim.opt.showmode = false

local function toggle_markdown_task()
  local mode = vim.api.nvim_get_mode().mode
  local start_line, end_line

  if mode == "v" or mode == "V" then
    local start_pos = vim.api.nvim_buf_get_mark(0, "<")
    local end_pos = vim.api.nvim_buf_get_mark(0, ">")
    start_line, end_line = start_pos[1], end_pos[1]
    local esc = vim.api.nvim_replace_termcodes("<Esc>", true, false, true)
    vim.api.nvim_feedkeys(esc, "n", true)
  else
    start_line, end_line = vim.fn.line("."), vim.fn.line(".")
  end

  for line_num = start_line, end_line do
    local line = vim.api.nvim_buf_get_lines(0, line_num - 1, line_num, false)[1]
    if line then
      local new_line = line
      if line:match("^%s*%- %[ %] ") then
        new_line = line:gsub("%- %[ %] ", "- [x] ", 1)
      elseif line:match("^%s*%- %[x%] ") then
        new_line = line:gsub("%- %[x%] ", "- [ ] ", 1)
      end
      if new_line ~= line then
        vim.api.nvim_buf_set_lines(0, line_num - 1, line_num, false, { new_line })
      end
    end
  end
end

vim.keymap.set("n", "<A-t>", "I- [ ] <Esc>", { desc = "Create Markdown task" })
vim.keymap.set("i", "<A-t>", "- [ ] ", { desc = "Create Markdown task" })
vim.keymap.set({ "n", "v" }, "<A-x>", toggle_markdown_task, { desc = "Toggle Markdown task" })
