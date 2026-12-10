-- ponytail: shims for nvim-autopairs, nvim-dap, obsidian.nvim, lualine, nvim-colorizer, plenary, treesj
local M = {}

function M.setup()
  if vim.fn.has('nvim-0.12') == 1 then
    if not vim.tbl_islist and vim.islist then
      vim.tbl_islist = function(t)
        return vim.islist(t)
      end
    end
  end

  if vim.validate then
    local original_validate = vim.validate
    local type_aliases = {
      s = "string", t = "table", n = "number",
      f = "function", b = "boolean", c = "callable",
    }
    vim.validate = function(opt, ...)
      if type(opt) == "table" and select("#", ...) == 0 then
        for name, spec in pairs(opt) do
          if type(spec) == "table" then
            local val = spec[1]
            local expected = type_aliases[spec[2]] or spec[2]
            local optional = spec[3]
            if not optional or val ~= nil then
              original_validate(name, val, expected)
            end
          end
        end
        return true
      end
      return original_validate(opt, ...)
    end
  end

  vim.tbl_flatten = function(t)
    return vim.iter(t):flatten(math.huge):totable()
  end
end

return M
