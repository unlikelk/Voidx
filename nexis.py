#!/usr/bin/env python3
"""Nexis CLI wrapper."""
import os
import sys

ROOT = os.path.dirname(os.path.abspath(__file__))
if ROOT not in sys.path:
    sys.path.insert(0, ROOT)

from nexis.cli import main

if __name__ == "__main__":
    main()
