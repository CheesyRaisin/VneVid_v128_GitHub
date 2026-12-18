@echo off
setlocal
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
python build_runtime_v128.py || exit /b 1
if not exist rsrc_windows_amd64.syso (go-winres make --in winres.json --arch amd64 || exit /b 1)
go build -trimpath -ldflags="-H windowsgui" -o Analiz_vneshnego_vida_v128.exe .
