# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

<#
  .SYNOPSIS
    Installs a cert into TrustedPublisher store on the machine that was used to
    sign the binary at PackagePath. This avoids the windows prompt during
    installation. Only use this if you can validate that the binary is safe.

  .DESCRIPTION
    Installs a cert into TrustedPublisher store on the machine that was used to
    sign the binary at PackagePath

  .PARAMETER PackagePath
    The absolute path to the location of the package. Only tested on msi
    installers, in theory should work on exe ones too.

  .EXAMPLE
    Install certificate that was used to sign VirtualBox.msi at C:\b\vbox

    PS> $package_path = C:\b\vbox\VirtualBox.msi

    PS> cert_workaround.ps1 -PackagePath $package_path

#>

[cmdletbinding()]
param (
  [String]$PackagePath # Binary that you need to pull certificate for
)

# Return object. To be returned as json to STDOUT
$invoke_obj = @{
  'Success' = $true
  'Output' = ''
  'ErrorInfo' = @{
    'Message' = ''
    'Line' = ''
    'PositionMessage' = ''
  }
}

# Trusted publisher store on windows machine
$publisher_store = "Cert:\LocalMachine\TrustedPublisher"

try{

  if ('PackagePath' -notin $PSBoundParameters.keys) {
    throw 'PackagePath was not provided and is a REQUIRED parameter'
  }

  # Get the signing certificate for the binary
  $bin_cert = Get-AuthenticodeSignature $($PackagePath) -ErrorAction Stop

  $cert_thumbprint = $bin_cert.SignerCertificate.Thumbprint
  # Check if the certificate is already installed on the machine
  Get-ChildItem "${publisher_store}\${cert_thumbprint}" -ErrorAction Stop

} catch [System.Management.Automation.ItemNotFoundException] {
  # We need to install the cert
  # Get CertStore and open it as read write
  $CertStore = Get-Item "${publisher_store}"
  $rw_flags = [System.Security.Cryptography.X509Certificates.OpenFlags]::ReadWrite
  $CertStore.Open(${rw_flags})
  # Add the required certificate
  $certificate = $bin_cert.SignerCertificate
  $CertStore.Add($certificate)
  # finish the job
  $CertStore.Close()

} catch [System.IO.FileNotFoundException] {
  # Cannot find anything at PackagePath?
  $invoke_obj.Success = $false
  $invoke_obj.ErrorInfo.Message = $_.Exception.Message
  $invoke_obj.ErrorInfo.Line = $_.Exception.CommandInvocation.Line
  $invoke_obj.ErrorInfo.PositionMessage = "Check ${PackagePath}"

} catch {
  $invoke_obj.Success = $false
  $invoke_obj.ErrorInfo.Message = $_.Exception.Message
  $invoke_obj.ErrorInfo.Line = $_.Exception.CommandInvocation.Line
  $invoke_obj.ErrorInfo.PositionMessage = $_.Exception.CommandInvocation.PositionMessage
} finally {
  $json = $invoke_obj | ConvertTo-Json -Compress -Depth 100
  $json
}
