# Python Legacy Framework

Source of truth: `CLAUDE.md` §Multi-Language Interaction Patterns.

## Status: Legacy

Python collectors in `src/collectors/python.d.plugin/` use the
`python_modules/bases/` framework. **Prefer Go for any new collector.** Python
support exists for backward compatibility only.

## Location

```
src/collectors/python.d.plugin/
├── python.d.plugin.in      ← Plugin entry point
├── python.d.conf           ← Global python.d config
├── python_modules/
│   └── bases/
│       ├── __init__.py
│       ├── charts.py       ← Chart/Dimension definitions
│       ├── collection.py   ← Collection base classes
│       ├── loaders.py      ← Config loaders
│       ├── loggers.py      ← Logging utilities
│       └── FrameworkServices/
│           ├── SimpleService.py     ← Base class for most collectors
│           ├── UrlService.py        ← HTTP/URL-based collectors
│           ├── SocketService.py     ← TCP socket collectors
│           ├── MySQLService.py      ← MySQL/MariaDB collectors
│           ├── ExecutableService.py ← Subprocess collectors
│           └── LogService.py        ← Log file collectors
└── <collector_name>/
    ├── <collector>.chart.py
    └── <collector>.conf
```

## Framework Base Classes (for reading old code)

### SimpleService

The most common base. Subclass and implement `get_data()`:

```python
from bases.FrameworkServices.SimpleService import SimpleService

class Service(SimpleService):
    def __init__(self, configuration=None, name=None):
        super().__init__(configuration=configuration, name=name)
        self.order = ['requests']
        self.definitions = {
            'requests': {
                'options': [None, 'Requests', 'requests/s', 'requests',
                            'myapp.requests', 'line'],
                'lines': [['requests_total', 'total', 'incremental']]
            }
        }

    def get_data(self):
        # Return dict of {dimension_id: int_value} or None on failure
        return {'requests_total': self._get_request_count()}
```

`get_data()` returning `None` creates a gap — same semantics as Go's
`Collect()` returning `nil`.

### UrlService

Adds HTTP fetching with configurable URL, timeout, and TLS:

```python
from bases.FrameworkServices.UrlService import UrlService

class Service(UrlService):
    def get_data(self):
        raw = self._get_raw_data()   # fetches self.url
        if not raw:
            return None
        # parse raw and return dict
```

## Migration Path

When migrating a Python collector to Go:

1. Read the Python collector to understand all metrics collected.
2. Create a new Go collector using the `/new-collector` command or the
   `go-collector` skill.
3. Ensure all metrics from the Python version are present in the Go version.
4. Keep the Python collector until the Go version reaches feature parity in a
   released version.

The `/migrate-python-collector` command automates this migration workflow.
