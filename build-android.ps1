#requires -Version 7.3
param([Parameter(Mandatory)][string]$Keystore, [string]$KeyAlias='m40')
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if (!$env:ANDROID_HOME -or !$env:M40_PASS) { throw 'Set ANDROID_HOME and M40_PASS' }
$Keystore = (Resolve-Path -LiteralPath $Keystore).Path
$bt = Join-Path $env:ANDROID_HOME 'build-tools/36.0.0'
$jar = Join-Path $env:ANDROID_HOME 'platforms/android-36/android.jar'
$previous = @{}
foreach ($name in 'CGO_ENABLED','GOOS','GOARCH') {
    $previous[$name] = [Environment]::GetEnvironmentVariable($name)
}
Push-Location -LiteralPath $PSScriptRoot
try {
    $out = Join-Path $PWD 'dist/android'
    $apk = Join-Path $PWD 'dist/m40-local-android-arm64.apk'
    New-Item -ItemType Directory -Force "$out/classes","$out/dex","$out/lib/arm64-v8a" | Out-Null
    $env:GOOS='android'
    $env:GOARCH='arm64'
    $env:CGO_ENABLED='0'
    go build -trimpath -buildvcs=false -ldflags='-s -w' -o "$out/lib/arm64-v8a/libm40.so" .
    & "$bt/aapt2.exe" compile --dir android/res -o "$out/res.zip"
    & "$bt/aapt2.exe" link -I $jar --manifest android/AndroidManifest.xml --min-sdk-version 26 --target-sdk-version 36 -o "$out/base.apk" "$out/res.zip"
    javac --release 8 -Xlint:-options -classpath $jar -encoding UTF-8 -d "$out/classes" android/MainActivity.java
    jar --create --file "$out/classes.jar" -C "$out/classes" .
    java -cp "$bt/lib/d8.jar" com.android.tools.r8.D8 --min-api 26 --lib $jar --output "$out/dex" "$out/classes.jar"
    $zip = [IO.Compression.ZipFile]::Open("$out/base.apk", 'Update')
    try {
        [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip,"$out/dex/classes.dex",'classes.dex') | Out-Null
        $lib = 'lib/arm64-v8a/libm40.so'
        [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip,"$out/$lib",$lib) | Out-Null
    } finally { $zip.Dispose() }
    & "$bt/zipalign.exe" -f -P 16 4 "$out/base.apk" "$out/aligned.apk"
    java -jar "$bt/lib/apksigner.jar" sign --ks $Keystore --ks-pass env:M40_PASS --ks-key-alias $KeyAlias --out $apk "$out/aligned.apk"
    java -jar "$bt/lib/apksigner.jar" verify --verbose $apk
    & "$bt/zipalign.exe" -c -P 16 4 $apk
    $hash = (Get-FileHash -LiteralPath $apk -Algorithm SHA256).Hash.ToLowerInvariant()
    Set-Content -LiteralPath "$apk.sha256" -Value "$hash  m40-local-android-arm64.apk" -Encoding ascii
    Write-Host "Ready in $apk"
} finally {
    foreach ($name in $previous.Keys) {
        [Environment]::SetEnvironmentVariable($name,$previous[$name])
    }
    Pop-Location
}
