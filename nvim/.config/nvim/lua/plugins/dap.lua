local mason = vim.fn.stdpath("data") .. "/mason"
local js_debug = mason .. "/packages/js-debug-adapter/js-debug/src/dapDebugServer.js"

local function dap_key(lhs, method, desc)
  return { lhs, function() require("dap")[method]() end, desc = desc }
end

local function prompt_binary(default)
  return vim.fn.input("Binary: ", default, "file")
end

return {
  {
    "mfussenegger/nvim-dap",
    dependencies = { "igorlfs/nvim-dap-view" },
    keys = {
      dap_key("<leader>Db", "toggle_breakpoint", "Debug: Toggle Breakpoint"),
      dap_key("<leader>Dc", "continue", "Debug: Continue"),
      dap_key("<leader>Di", "step_into", "Debug: Step Into"),
      dap_key("<leader>Do", "step_over", "Debug: Step Over"),
      dap_key("<leader>DO", "step_out", "Debug: Step Out"),
      dap_key("<leader>Ds", "run_to_cursor", "Debug: Run To Cursor"),
      dap_key("<leader>Dr", "restart", "Debug: Restart"),
      dap_key("<leader>Dt", "terminate", "Debug: Terminate"),
      {
        "<leader>DB",
        function() require("dap").set_breakpoint(vim.fn.input("Condition: ")) end,
        desc = "Debug: Conditional Breakpoint",
      },
      {
        "<leader>Dv",
        function() require("dap-view").toggle() end,
        desc = "Debug: Toggle View",
      },
      {
        "<leader>DV",
        function() require("dap-view").virtual_text_toggle() end,
        desc = "Debug: Toggle Inline Values",
      },
    },
    config = function()
      local dap = require("dap")

      dap.adapters.codelldb = {
        type = "server",
        port = "${port}",
        executable = { command = mason .. "/bin/codelldb", args = { "--port", "${port}" } },
      }

      dap.adapters.delve = {
        type = "server",
        port = "${port}",
        executable = {
          command = mason .. "/bin/dlv",
          args = { "dap", "-l", "127.0.0.1:${port}" },
        },
      }

      dap.adapters["pwa-node"] = {
        type = "server",
        port = "${port}",
        executable = { command = "node", args = { js_debug, "${port}" } },
      }

      dap.configurations.c = {
        {
          name = "Launch executable",
          type = "codelldb",
          request = "launch",
          program = function() return prompt_binary(vim.fn.getcwd() .. "/a.out") end,
          cwd = "${workspaceFolder}",
          stopOnEntry = false,
        },
      }
      dap.configurations.cpp = dap.configurations.c
      dap.configurations.zig = dap.configurations.c

      dap.configurations.rust = {
        {
          name = "Launch target/debug binary",
          type = "codelldb",
          request = "launch",
          program = function() return prompt_binary(vim.fn.getcwd() .. "/target/debug/") end,
          cwd = "${workspaceFolder}",
          stopOnEntry = false,
        },
      }

      dap.configurations.go = {
        { name = "Launch file", type = "delve", request = "launch", program = "${file}" },
        {
          name = "Launch package",
          type = "delve",
          request = "launch",
          program = "${workspaceFolder}",
        },
        {
          name = "Attach to process",
          type = "delve",
          request = "attach",
          mode = "local",
          processId = require("dap.utils").pick_process,
        },
      }

      dap.configurations.typescript = {
        {
          name = "Launch file",
          type = "pwa-node",
          request = "launch",
          program = "${file}",
          cwd = "${workspaceFolder}",
          sourceMaps = true,
          skipFiles = { "<node_internals>/**" },
        },
        {
          name = "Attach to process",
          type = "pwa-node",
          request = "attach",
          processId = require("dap.utils").pick_process,
          cwd = "${workspaceFolder}",
        },
      }
      dap.configurations.javascript = dap.configurations.typescript

      require("dap-view").setup({
        virtual_text = { enabled = true },
        auto_toggle = true,
      })
    end,
  },
}
