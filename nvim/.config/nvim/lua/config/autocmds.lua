local augroup = vim.api.nvim_create_augroup("baliharko_user", { clear = true })

vim.api.nvim_create_autocmd("TextYankPost", {
  group = augroup,
  pattern = "*",
  callback = function()
    vim.hl.on_yank()
  end,
  desc = "Briefly highlight yanked text",
})

vim.api.nvim_create_autocmd("FileType", {
  group = augroup,
  pattern = "*",
  callback = function()
    vim.opt_local.formatoptions:remove({ "c", "r", "o" })
  end,
  desc = "Disable auto comment continuation",
})

vim.api.nvim_create_autocmd("BufWritePre", {
  group = augroup,
  pattern = "*.go",
  callback = function(args)
    vim.lsp.buf.format({ bufnr = args.buf, async = false })
  end,
  desc = "gofmt Go files via gopls on save",
})

-- Normal editing only needs to check the current file. Checking every
-- file on each short pause adds work as more files remain visible.
vim.api.nvim_create_autocmd({ "BufEnter", "CursorHold" }, {
  group = augroup,
  callback = function(args)
    if vim.bo[args.buf].buftype == "" then
      vim.cmd.checktime({ args = { tostring(args.buf) } })
    end
  end,
  desc = "Check the current file for external edits",
})

-- Returning from another app or a terminal command may affect several files.
vim.api.nvim_create_autocmd({ "FocusGained", "TermClose", "TermLeave" }, {
  group = augroup,
  callback = function()
    vim.cmd.checktime()
  end,
  desc = "Check files after external work",
})

vim.api.nvim_create_autocmd("FileChangedShellPost", {
  group = augroup,
  callback = function(args)
    vim.notify(vim.fn.fnamemodify(args.file, ":t") .. " changed on disk, buffer reloaded", vim.log.levels.WARN)
  end,
  desc = "Report buffers reloaded from disk",
})
