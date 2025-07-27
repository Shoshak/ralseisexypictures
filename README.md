# Compile

## Windows

`uv run nuitka.cmd --onefile --windows-console-mode=disable --include-data-dir=./resources=resources .\main.py`

## Linux

`uv run nuitka --onefile --include-data-dir=./resources=resources ./main.py`
