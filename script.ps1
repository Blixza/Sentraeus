param (
    [string]$EnvFile = ".env"
)

if (-not (Test-Path $EnvFile)) {
    Write-Error "File $EnvFile not found"
    exit 1
}

$content = Get-Content $EnvFile -Raw

$regex = '(?ms)^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(?:
    "(.*?)" |
    ''(.*?)'' |
    ([^\r\n#]+)
)'

$matches = [regex]::Matches($content, $regex)

foreach ($match in $matches) {
    $name = $match.Groups[1].Value

    if ($match.Groups[2].Success) {
        $value = $match.Groups[2].Value
    }
    elseif ($match.Groups[3].Success) {
        $value = $match.Groups[3].Value
    }
    else {
        $value = $match.Groups[4].Value.Trim()
    }

    $value = $value -replace "`r", ""

    Set-Item -Path "Env:$name" -Value $value
}
