return {
  {
    'chomosuke/typst-preview.nvim',
    ft = 'typst',
    build = function() require('typst-preview').update() end,
    opts = {
      auto_start = false,
      invert_colors = 'never',
    },
    keys = {
      { '<leader>tp', '<cmd>TypstPreview<cr>', desc = 'Typst: Start preview' },
      { '<leader>tk', '<cmd>TypstPreviewStop<cr>', desc = 'Typst: Stop preview' },
      { '<leader>tt', '<cmd>TypstPreviewToggle<cr>', desc = 'Typst: Toggle preview' },
      {
        '<leader>tr',
        '<cmd>TypstPreviewStop<cr><cmd>TypstPreview<cr>',
        desc = 'Typst: Restart preview',
      },
      { '<leader>tys', '<cmd>TypstPreviewSyncCursor<cr>', desc = 'Typst: Sync cursor ↔ preview' },
      { '<leader>tw', function()
        local f = vim.fn.expand('%:p')
        local pdf = vim.fn.expand('%:p:r') .. '.pdf'
        vim.fn.jobstart({ 'typst', 'watch', f, pdf }, { detach = true })
        vim.notify('typst watch started', vim.log.levels.INFO)
      end, desc = 'Typst: Start watch (auto-recompile on save)' },
      { '<leader>tyc', '<cmd>!typst compile % %:r.pdf<cr>', desc = 'Typst: Compile once → PDF' },
      {
        '<leader>to',
        '<cmd>!sioyek %:r.pdf &>/dev/null &<cr>',
        desc = 'Typst: Open PDF in Sioyek (new tab)',
      },
      { '<leader>mm', function()
        local row, col = unpack(vim.api.nvim_win_get_cursor(0))
        vim.api.nvim_buf_set_text(0, row - 1, col, row - 1, col, { '$$' })
        vim.api.nvim_win_set_cursor(0, { row, col + 1 })
        vim.cmd('startinsert')
      end, desc = 'Insert inline math $$' },
      { '<leader>MM', function()
        local row, col = unpack(vim.api.nvim_win_get_cursor(0))
        vim.api.nvim_buf_set_text(0, row - 1, col, row - 1, col, { '$  $' })
        vim.api.nvim_win_set_cursor(0, { row, col + 2 })
        vim.cmd('startinsert')
      end, desc = 'Insert display math $ $' },
    },
    init = function()
      vim.api.nvim_create_autocmd('BufNewFile', {
        pattern = '*.typ',
        group = vim.api.nvim_create_augroup('TypstSkeleton', { clear = true }),
        callback = function()
          local template = {
            '#import "@local/stoic:1.0.0": stoic-doc',
            '#show: stoic-doc',
            '',
            '= ',
            '',
          }
          vim.api.nvim_buf_set_lines(0, 0, -1, false, template)
          vim.api.nvim_win_set_cursor(0, { 4, 2 })
        end,
      })
    end,
  },
}
