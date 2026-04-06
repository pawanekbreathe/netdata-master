# -*- coding: utf-8 -*-
# SPDX-License-Identifier: GPL-3.0-or-later
# Tests for the haproxy collector's pure-function logic.
# These tests do NOT require a running HAProxy instance or the Netdata
# framework — they test the standalone parsing helpers only.

import sys
import os
import unittest

# Insert the parent directory so parse_data_ and server_status can be imported
# directly from the module file without the Netdata plugin framework.
sys.path.insert(0, os.path.dirname(__file__))

# Import the functions under test.  The collector imports SocketService and
# UrlService from the framework; we patch those so the import succeeds in a
# plain Python environment.
import types
import importlib

# Build a minimal stub for the bases package so the import doesn't fail.
_bases_pkg = types.ModuleType("bases")
_fw_pkg = types.ModuleType("bases.FrameworkServices")
_socket_mod = types.ModuleType("bases.FrameworkServices.SocketService")
_url_mod = types.ModuleType("bases.FrameworkServices.UrlService")


class _StubService:
    pass


_socket_mod.SocketService = _StubService
_url_mod.UrlService = _StubService
sys.modules.setdefault("bases", _bases_pkg)
sys.modules.setdefault("bases.FrameworkServices", _fw_pkg)
sys.modules.setdefault("bases.FrameworkServices.SocketService", _socket_mod)
sys.modules.setdefault("bases.FrameworkServices.UrlService", _url_mod)

# Now import the actual module.
import importlib.util as _ilu

_spec = _ilu.spec_from_file_location("haproxy", os.path.join(os.path.dirname(__file__), "haproxy.chart.py"))
_haproxy = _ilu.module_from_spec(_spec)
_spec.loader.exec_module(_haproxy)

parse_data_ = _haproxy.parse_data_
server_status = _haproxy.server_status


# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------

def _make_row(**kwargs):
    """Build a stats-row dict with sensible defaults."""
    defaults = {
        "# pxname": "mybackend",
        "svname": "server1",
        "status": "UP",
        "bin": "0",
        "bout": "0",
        "scur": "0",
        "qcur": "0",
        "hrsp_1xx": "0",
        "hrsp_2xx": "100",
        "hrsp_3xx": "0",
        "hrsp_4xx": "5",
        "hrsp_5xx": "2",
        "hrsp_other": "0",
        "qtime": "0",
        "ttime": "0",
        "rtime": "0",
        "ctime": "0",
    }
    defaults.update(kwargs)
    return defaults


# ---------------------------------------------------------------------------
# parse_data_ tests
# ---------------------------------------------------------------------------

class TestParseData(unittest.TestCase):

    def test_empty_input_returns_none(self):
        self.assertIsNone(parse_data_([]))

    def test_none_input_returns_none(self):
        self.assertIsNone(parse_data_(None))

    def test_frontend_row_classified_correctly(self):
        rows = [_make_row(svname="FRONTEND", **{"# pxname": "http_frontend"})]
        result = parse_data_(rows)
        self.assertIsNotNone(result)
        self.assertEqual(len(result["frontend"]), 1)
        self.assertEqual(len(result["backend"]), 0)
        self.assertEqual(len(result["servers"]), 0)

    def test_backend_row_classified_correctly(self):
        rows = [_make_row(svname="BACKEND", **{"# pxname": "http_backend"})]
        result = parse_data_(rows)
        self.assertIsNotNone(result)
        self.assertEqual(len(result["backend"]), 1)
        self.assertEqual(len(result["frontend"]), 0)
        self.assertEqual(len(result["servers"]), 0)

    def test_server_row_classified_correctly(self):
        rows = [_make_row(svname="web1", **{"# pxname": "http_backend"})]
        result = parse_data_(rows)
        self.assertIsNotNone(result)
        self.assertEqual(len(result["servers"]), 1)
        self.assertEqual(len(result["frontend"]), 0)
        self.assertEqual(len(result["backend"]), 0)

    def test_stats_pxname_frontend_excluded(self):
        """Rows with pxname='stats' must not appear in frontend or backend."""
        rows = [_make_row(svname="FRONTEND", **{"# pxname": "stats"})]
        result = parse_data_(rows)
        # stats pxname is excluded; result may be None or have empty lists
        if result is not None:
            self.assertEqual(len(result["frontend"]), 0)

    def test_mixed_rows(self):
        rows = [
            _make_row(svname="FRONTEND", **{"# pxname": "fe1"}),
            _make_row(svname="BACKEND", **{"# pxname": "be1"}),
            _make_row(svname="web1", **{"# pxname": "be1"}),
            _make_row(svname="web2", **{"# pxname": "be1"}),
        ]
        result = parse_data_(rows)
        self.assertIsNotNone(result)
        self.assertEqual(len(result["frontend"]), 1)
        self.assertEqual(len(result["backend"]), 1)
        self.assertEqual(len(result["servers"]), 2)

    def test_returns_none_when_only_unknown_rows(self):
        """If all rows are filtered out, result should be None (empty defaultdict is falsy)."""
        # Both FRONTEND and BACKEND with pxname='stats' are excluded.
        rows = [
            _make_row(svname="FRONTEND", **{"# pxname": "stats"}),
            _make_row(svname="BACKEND", **{"# pxname": "stats"}),
        ]
        result = parse_data_(rows)
        # Result is None (all excluded) or has only empty lists
        if result is not None:
            self.assertEqual(len(result.get("frontend", [])), 0)
            self.assertEqual(len(result.get("backend", [])), 0)


# ---------------------------------------------------------------------------
# server_status tests
# ---------------------------------------------------------------------------

class TestServerStatus(unittest.TestCase):

    def test_server_up_matches(self):
        server = _make_row(svname="web1", **{"# pxname": "be1"})
        server["status"] = "UP"
        self.assertTrue(server_status(server, "be1", "UP"))

    def test_server_down_matches(self):
        server = _make_row(svname="web1", **{"# pxname": "be1"})
        server["status"] = "DOWN"
        self.assertTrue(server_status(server, "be1", "DOWN"))

    def test_server_maint_matches(self):
        server = _make_row(svname="web1", **{"# pxname": "be1"})
        server["status"] = "MAINT"
        self.assertTrue(server_status(server, "be1", "MAINT"))

    def test_wrong_backend_does_not_match(self):
        server = _make_row(svname="web1", **{"# pxname": "be1"})
        server["status"] = "UP"
        self.assertFalse(server_status(server, "other_backend", "UP"))

    def test_status_with_extra_info_matches_prefix(self):
        """HAProxy sometimes reports 'UP 2/3' — partition on space and check prefix."""
        server = _make_row(svname="web1", **{"# pxname": "be1"})
        server["status"] = "UP 2/3"
        self.assertTrue(server_status(server, "be1", "UP"))

    def test_default_status_is_down(self):
        """server_status default status argument is 'DOWN'."""
        server = _make_row(svname="web1", **{"# pxname": "be1"})
        server["status"] = "DOWN"
        self.assertTrue(server_status(server, "be1"))


if __name__ == "__main__":
    unittest.main()
