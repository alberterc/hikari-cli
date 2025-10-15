Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$buildDir = Join-Path $PSScriptRoot "../build/"
$buildSubCmdsDir = Join-Path $buildDir "hikari-subcmd"


# ----------------------------------------
# Create build directory
# ----------------------------------------
if (-not (Test-Path $buildDir))
{
	New-Item -Path $buildDir -ItemType Directory | Out-Null
	if (-not (Test-Path $buildSubCmdsDir))
	{
		New-Item -Path $buildSubCmdsDir -ItemType Directory | Out-Null
	}
}


# ----------------------------------------
# Delete all content in build directory
# ----------------------------------------
if (Test-Path $buildDir)
{
	if (Test-Path $buildSubCmdsDir)
	{
		Remove-Item -Path $buildSubCmdsDir -Recurse -Force
	}
	Remove-Item -Path $buildDir -Recurse -Force
}


# ----------------------------------------
# Build dispatcher 
# ----------------------------------------
Write-Host "Building dispatcher..."
Push-Location (Join-Path $PSScriptRoot "../dispatcher/") 
$dispatcherFile = "./hikari.go"
go build -o (Join-Path $buildDir "hikari.exe") $dispatcherFile
Pop-Location


# ----------------------------------------
# Build Go Subcommands
# ----------------------------------------
$goSubCmdsDir = Join-Path $PSScriptRoot "../go/"
if (Test-Path $goSubCmdsDir)
{
	Write-Host "Building Go subcommands..."
	$goSubCmds = Get-ChildItem -Path $goSubCmdsDir -Recurse -Filter "*.go" | Select-Object -ExpandProperty FullName

	foreach ($file in $goSubCmds)
	{
		$name = [System.IO.Path]::GetFileNameWithoutExtension($file)
		$dir = Split-Path $file -Parent
		Write-Host "Building $name.exe from $file..."
		Push-Location $dir 
		go build -o (Join-Path $buildSubCmdsDir "$name.exe") (Split-Path $file -Leaf) 
		Pop-Location
	}

}


# ----------------------------------------
# Build Python Subcommands
# ----------------------------------------
$pythonSubCmdsDir = Join-Path $PSScriptRoot "../python/"
if (Test-Path $pythonSubCmdsDir)
{
	Write-Host "Building Python subcommands..."
	$pythonSubCmds = Get-ChildItem -Path $pythonSubCmdsDir -Recurse -Filter "*.py" | Select-Object -ExpandProperty FullName

	foreach ($file in $pythonSubCmds)
	{
		$name = [System.IO.Path]::GetFileNameWithoutExtension($file)
		$dir = Split-Path $file -Parent
		Write-Host "Freezing $name.exe from $file..."
		Push-Location $dir 
		pyinstaller --onefile --distpath $buildSubCmdsDir (Split-Path $file -Leaf) 
		Pop-Location
	}
}

