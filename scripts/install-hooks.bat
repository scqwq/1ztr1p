@echo off

git rev-parse --is-inside-work-tree >nul 2>nul

if errorlevel 1 (
    echo Current directory is not a Git repository.
    pause
    exit /b 1
)

git config core.hooksPath .githooks

if errorlevel 1 (
    echo Failed to install Git hooks.
    pause
    exit /b 1
)

echo Git hooks installed successfully.
echo hooksPath = .githooks
pause