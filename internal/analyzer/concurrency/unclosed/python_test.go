package unclosed

import (
	"testing"
)

func TestAnalyze_PythonWarns(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{
			name:    "P1 json load",
			path:    "a.py",
			content: "import json\ndef f(self, path):\n    handle = open(path)\n    return json.load(handle)\n",
			want:    []string{"a.py:3"},
		},
		{
			name:    "P2 for loop",
			path:    "a.py",
			content: "def f(self, path):\n    handle = open(path)\n    for line in handle:\n        print(line)\n",
			want:    []string{"a.py:2"},
		},
		{
			name:    "P3 zip listing",
			path:    "a.py",
			content: "import zipfile\ndef f(self, path):\n    archive = zipfile.ZipFile(path)\n    return archive.namelist()\n",
			want:    []string{"a.py:3"},
		},
		{
			name:    "P4 aiofiles read",
			path:    "a.py",
			content: "import aiofiles\nasync def f(path):\n    handle = await aiofiles.open(path)\n    await handle.read()\n",
			want:    []string{"a.py:3"},
		},
		{
			name:    "path open",
			path:    "a.py",
			content: "from pathlib import Path\ndef f(self, path):\n    handle = Path(path).open()\n    handle.read()\n",
			want:    []string{"a.py:3"},
		},
		{
			name:    "pathlib path open",
			path:    "a.py",
			content: "import pathlib\ndef f(self, path):\n    handle = pathlib.Path(path).open()\n    handle.read()\n",
			want:    []string{"a.py:3"},
		},
		{
			name:    "a method named open is no shadow",
			path:    "a.py",
			content: "class A:\n    def open(self):\n        pass\ndef f(self, path):\n    handle = open(path)\n    handle.read()\n",
			want:    []string{"a.py:5"},
		},
	})
}

func TestAnalyze_PythonStaysQuiet(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{
			name:    "a chained assignment keeps it on self",
			path:    "a.py",
			content: "def f(self, path):\n    self.out = out = open(path, \"w\")\n    out.write(\"x\")\n",
		},
		{
			name:    "a write handed over as a value",
			path:    "a.py",
			content: "def f(path, listen):\n    handle = open(path, \"w\")\n    listen(handle.write)\n",
		},
		{
			name:    "a star import may bring another open",
			path:    "a.py",
			content: "from project.store import *\n\ndef f(path):\n    handle = open(path)\n    handle.read()\n",
		},
		{
			name: "P5 with open", path: "a.py",
			content: "def f(self, path):\n    with open(path) as handle:\n        handle.read()\n",
		},
		{
			name:    "P6 entered later",
			path:    "a.py",
			content: "def f(self, path):\n    handle = open(path)\n    with handle:\n        handle.read()\n",
		},
		{
			name:    "P7 finally close",
			path:    "a.py",
			content: "def f(self, path):\n    handle = open(path)\n    try:\n        handle.read()\n    finally:\n        handle.close()\n",
		},
		{
			name: "P8 returned", path: "a.py",
			content: "def f(self, path):\n    handle = open(path)\n    return handle\n",
		},
		{
			name: "P8 yielded", path: "a.py",
			content: "def f(self, path):\n    handle = open(path)\n    yield handle\n",
		},
		{
			name: "P8 stored on self", path: "a.py",
			content: "def f(self, path):\n    self.handle = open(path)\n",
		},
		{
			name:    "P9 cleanup registered",
			path:    "a.py",
			content: "def f(self, path):\n    handle = open(path)\n    self.addCleanup(handle.close)\n",
		},
		{
			name:    "P10 csv reader",
			path:    "a.py",
			content: "import csv\ndef f(self, path):\n    handle = open(path)\n    rows = csv.reader(handle)\n",
		},
		{
			name:    "P11 closing",
			path:    "a.py",
			content: "from contextlib import closing\ndef f(self, path):\n    handle = open(path)\n    with closing(handle):\n        handle.read()\n",
		},
		{
			name:    "P12 global",
			path:    "a.py",
			content: "def f(self, path):\n    global handle\n    handle = open(path)\n    handle.read()\n",
		},
		{
			name:    "P13 project open",
			path:    "a.py",
			content: "from app.store import open\ndef f(self, path):\n    handle = open(path)\n    handle.read()\n",
		},
		{
			name:    "P14 other resources",
			path:    "a.py",
			content: "from urllib.request import urlopen\nimport sqlite3\nfrom tempfile import NamedTemporaryFile\ndef f(self, path):\n    page = urlopen(path)\n    page.read()\n    base = sqlite3.connect(path)\n    base.cursor()\n    spool = NamedTemporaryFile()\n    spool.read()\n",
		},
		{
			name:    "P15 generator over the handle",
			path:    "a.py",
			content: "def f(self, path):\n    handle = open(path)\n    return (line for line in handle)\n",
		},
		{
			name:    "P16 zip member",
			path:    "a.py",
			content: "def f(self, path):\n    member = self.archive.open(path)\n    member.read()\n",
		},
		{
			name:    "P17 module defines open",
			path:    "a.py",
			content: "def open(path):\n    return path\ndef f(self, path):\n    handle = open(path)\n    handle.read()\n",
		},
		{
			name:    "module binds open",
			path:    "a.py",
			content: "open = make()\ndef f(self, path):\n    handle = open(path)\n    handle.read()\n",
		},
		{
			name:    "a local named like a module",
			path:    "a.py",
			content: "def f(self, path):\n    io = self.stream\n    handle = io.open(path)\n    handle.read()\n",
		},
		{
			name:    "path class of the project",
			path:    "a.py",
			content: "from app.routes import Path\ndef f(self, path):\n    handle = Path(path).open()\n    handle.read()\n",
		},
	})
}
