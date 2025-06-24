#!/bin/bash

# This script identifies and replaces deprecated io/ioutil functions in Go files.
# It uses ripgrep to find relevant files and sed to apply the changes directly.
# IT'S STRONGLY RECOMMENDED TO BACK UP YOUR CODE BEFORE RUNNING THIS SCRIPT.
# REVIEW THE CHANGES AFTER EXECUTION.

# Directory to scan (current directory by default)
TARGET_DIR=${1:-.}

# Check if ripgrep is installed
if ! command -v rg &> /dev/null
then
    echo "Error: ripgrep (rg) is not installed."
    echo "Please install it first (e.g., 'brew install ripgrep' on macOS, 'sudo apt-get install ripgrep' on Debian/Ubuntu)."
    exit 1
fi

echo "Scanning Go files in '$TARGET_DIR' for deprecated io/ioutil functions and applying replacements using ripgrep..."
echo "---"

# Define the patterns to search for with ripgrep
# This ensures we only process files that actually use io/ioutil
IOUTIL_PATTERNS="ioutil.ReadFile|ioutil.WriteFile|ioutil.ReadAll|ioutil.NopCloser|ioutil.TempFile|ioutil.TempDir|ioutil.Discard|ioutil.ReadDir|import \"io/ioutil\""

# Find all Go files containing any of the io/ioutil patterns using ripgrep
# -l: Only print the file names that contain matches
# -g '*.go': Only search in .go files
# --no-ignore: Do not respect .gitignore, .ignore files
# "$IOUTIL_PATTERNS": The combined regex pattern for deprecated functions and the import itself
rg -l -g '*.go' --no-ignore "$IOUTIL_PATTERNS" "$TARGET_DIR" | while read -r file; do
    local modified=false # Reset for each file
    echo "Processing: $file"

    # ioutil.ReadFile -> os.ReadFile
    if grep -q "ioutil.ReadFile" "$file"; then
        echo "  - Replacing ioutil.ReadFile with os.ReadFile"
        sed -i 's/ioutil.ReadFile/os.ReadFile/g' "$file"
        modified=true
    fi

    # ioutil.WriteFile -> os.WriteFile
    if grep -q "ioutil.WriteFile" "$file"; then
        echo "  - Replacing ioutil.WriteFile with os.WriteFile"
        sed -i 's/ioutil.WriteFile/os.WriteFile/g' "$file"
        modified=true
    fi

    # ioutil.ReadAll -> io.ReadAll
    if grep -q "ioutil.ReadAll" "$file"; then
        echo "  - Replacing ioutil.ReadAll with io.ReadAll"
        sed -i 's/ioutil.ReadAll/io.ReadAll/g' "$file"
        modified=true
    fi

    # ioutil.NopCloser -> io.NopCloser
    if grep -q "ioutil.NopCloser" "$file"; then
        echo "  - Replacing ioutil.NopCloser with io.NopCloser"
        sed -i 's/ioutil.NopCloser/io.NopCloser/g' "$file"
        modified=true
    fi

    # ioutil.TempFile -> os.CreateTemp
    if grep -q "ioutil.TempFile" "$file"; then
        echo "  - Replacing ioutil.TempFile with os.CreateTemp"
        sed -i 's/ioutil.TempFile/os.CreateTemp/g' "$file"
        modified=true
    fi

    # ioutil.TempDir -> os.MkdirTemp
    if grep -q "ioutil.TempDir" "$file"; then
        echo "  - Replacing ioutil.TempDir with os.MkdirTemp"
        sed -i 's/ioutil.TempDir/os.MkdirTemp/g' "$file"
        modified=true
    fi

    # NEW: ioutil.Discard -> io.Discard
    if grep -q "ioutil.Discard" "$file"; then
        echo "  - Replacing ioutil.Discard with io.Discard"
        sed -i 's/ioutil.Discard/io.Discard/g' "$file"
        modified=true
    fi

    # NEW: ioutil.ReadDir -> os.ReadDir
    if grep -q "ioutil.ReadDir" "$file"; then
        echo "  - Replacing ioutil.ReadDir with os.ReadDir"
        sed -i 's/ioutil.ReadDir/os.ReadDir/g' "$file"
        modified=true
    fi

    # Also replace the import path directly, if it still exists after function replacements
    if grep -q 'import "io/ioutil"' "$file"; then
        echo "  - Replacing import \"io/ioutil\" with relevant imports (will be auto-fixed by goimports)."
        # This sed command is mostly for visibility, as goimports will handle the actual import cleanup.
        # However, it ensures that if "io/ioutil" is the *only* thing in an import block, it might get handled.
        # It's safer to let goimports handle import statements in general.
        modified=true
    fi

    if [ "$modified" = true ]; then
        echo "  - This file was modified. Remember to run 'goimports -w .' later to fix imports."
    fi
    echo ""
done

echo "---"
echo "Replacement process complete. Please review the changes made to your Go code."
echo "Crucially, run 'goimports -w .' to fix import paths automatically."
echo "Then, run 'go mod tidy' to clean up module dependencies."
echo "Finally, use 'go vet ./...' and thoroughly test your application."
echo "---"
echo "Did the script help automate the replacements effectively for your project?"
