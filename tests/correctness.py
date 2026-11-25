#!/usr/bin/env python3
"""Isolated cache and installer regressions; never source the user's config."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]

class CacheTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="dotfiles-cache-")
        self.addCleanup(self.tmp.cleanup)
        self.cache = Path(self.tmp.name) / "cache with spaces" / "init.zsh"

    def command(self, generator):
        return ["/bin/zsh", "-dfc", 'source "$1"; generate() { ' + generator + '; }; _zsh_write_init_cache "$2" generate',
                "test", str(ROOT / "zsh/.config/zsh/init-cache.zsh"), str(self.cache)]

    def test_concurrent_rebuilds_publish_only_complete_files(self):
        processes = [subprocess.Popen(self.command('print "typeset -g CACHE_TOKEN=token$i"; sleep 0.05; print "typeset -g CACHE_END=token$i"'),
                      env=dict(os.environ, i=str(i)), stdout=subprocess.PIPE, stderr=subprocess.PIPE) for i in range(16)]
        for process in processes:
            out, err = process.communicate(timeout=10)
            self.assertEqual(process.returncode, 0, err.decode())
        lines = self.cache.read_text().splitlines()
        self.assertEqual(len(lines), 2)
        self.assertEqual(lines[0].split("=")[1], lines[1].split("=")[1])
        self.assertEqual(list(self.cache.parent.iterdir()), [self.cache])
        self.assertEqual(self.cache.stat().st_mode & 0o777, 0o600)

    def test_failed_or_invalid_generation_preserves_previous_cache(self):
        self.cache.parent.mkdir()
        self.cache.write_text("typeset -g PREVIOUS=valid\n")
        for generator in ('print partial; return 1', 'print "if then"'):
            result = subprocess.run(self.command(generator), capture_output=True)
            self.assertNotEqual(result.returncode, 0)
            self.assertEqual(self.cache.read_text(), "typeset -g PREVIOUS=valid\n")
            self.assertEqual(list(self.cache.parent.iterdir()), [self.cache])

    def test_empty_generation_is_valid(self):
        subprocess.run(self.command(":"), check=True)
        self.assertEqual(self.cache.read_text(), "")

@unittest.skipUnless(shutil.which("tmux"), "tmux required")
class InstallerTests(unittest.TestCase):
    def test_private_server_is_removed_on_success_and_failure(self):
        for result in (0, 1):
            with self.subTest(result=result), tempfile.TemporaryDirectory(prefix="dotfiles-installer-") as tmp:
                root = Path(tmp)
                scripts = root / "plugins/tpm/scripts"
                scripts.mkdir(parents=True)
                installer = scripts / "install_plugins.sh"
                installer.write_text('#!/bin/sh\n' +
                    'tmux display-message -p "#{socket_path}" > "$HOME/socket-used"\n' +
                    'tmux show-environment -g TMUX_PLUGIN_MANAGER_PATH > "$HOME/plugin-path"\n' +
                    'exit ' + str(result) + '\n')
                installer.chmod(0o755)
                env = dict(os.environ, HOME=tmp, TMPDIR=tmp, TMUX="/nonexistent/live-server,1,0",
                           TMUX_PLUGIN_MANAGER_PATH=str(root / "plugins"), TPM_DIR=str(scripts.parent))
                run = subprocess.run(["bash", str(ROOT / "scripts/install_tmux_plugins.sh")], env=env, capture_output=True, text=True, timeout=15)
                self.assertEqual(run.returncode, result, run.stderr)
                socket = Path((root / "socket-used").read_text().strip())
                self.assertTrue(socket.parent.name.startswith("dotfiles-tpm."))
                self.assertFalse(socket.parent.exists())
                self.assertIn(str(root / "plugins"), (root / "plugin-path").read_text())

if __name__ == "__main__":
    unittest.main()
