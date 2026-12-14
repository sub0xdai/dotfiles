local function InsertTemplate()
    local templates_dir = vim.fn.expand("~/1-projects/vaults/sub0x_vault/6-templates")
    Snacks.picker.files({
        title = "Insert Template",
        cwd = templates_dir,
        confirm = function(picker, item)
            if item and item.file then
                local file_content = vim.fn.readfile(item.file)
                vim.api.nvim_put(file_content, "", true, true)
            end
            picker:close()
        end,
    })
end

return {
    "obsidian-nvim/obsidian.nvim",
    version = "*",
    lazy = true,
    ft = "markdown",
    cmd = "Obsidian",
    dependencies = {
        "nvim-lua/plenary.nvim",
    },
    keys = {
        { "<leader>otd", "<cmd>Obsidian today<cr>", desc = "[O]bsidian [t]o[d]ay" },
        { "<leader>oo", "<cmd>Obsidian open<cr>", desc = "[O]bsidian [O]pen" },
        { "<leader>os", "<cmd>Obsidian search<cr>", desc = "[O]bsidian [S]earch" },
        { "<leader>on", "<cmd>Obsidian new<cr>", desc = "[O]bsidian [N]ew" },
        { "<leader>ob", "<cmd>Obsidian backlinks<cr>", desc = "[O]bsidian [B]acklinks" },
        { "<leader>ot", "<cmd>Obsidian template<cr>", desc = "[O]bsidian [T]emplate" },
        { "<leader>at", "<cmd>lua InsertTemplate()<cr>", desc = "[A]lt [T]emplate" },
        {
            "<leader>oqs",
            "<cmd>vsplit | Obsidian quick_switch<cr>",
            desc = "[O]bsidian [Q]uick[S]witch",
        },
        { "<leader>ofl", "<cmd>Obsidian follow_link<cr>", desc = "[O]bsidian [F]ollow[L]ink" },
        { "<leader>opi", "<cmd>Obsidian paste_img<cr>", desc = "[O]bsidian [P]aste[I]mg" },
        { "<leader>oen", "<cmd>Obsidian extract_note<cr>", desc = "[O]bsidian [E]xtract[N]ote" },
        { "<leader>ol", "<cmd>Obsidian links<cr>", desc = "[O]bsidian [L]inks" },
        {
            "<leader>oc",
            "<cmd>Obsidian toggle_checkbox<cr>",
            desc = "[O]bsidian toggle [c]heckbox",
        },
    },
    init = function()
        _G.InsertTemplate = InsertTemplate

        local group = vim.api.nvim_create_augroup("sub0x-obsidian-markdown", { clear = true })

        vim.api.nvim_create_autocmd("FileType", {
            group = group,
            pattern = "markdown",
            callback = function(args)
                require("sub0x.core.obsidian").setup_markdown_buffer(args.buf)
            end,
        })
    end,
    opts = function()
        return require("sub0x.core.obsidian").opts()
    end,
    config = function(_, opts)
        require("obsidian").setup(opts)
        require("sub0x.core.obsidian").patch_template_substitutions()
    end,
}
