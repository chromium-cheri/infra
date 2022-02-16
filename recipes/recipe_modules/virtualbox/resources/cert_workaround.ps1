
[cmdletbinding()]
param (
  [String]$PackagePath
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

try{
  if ('PackagePath' -notin $PSBoundParameters.keys) {
    throw 'PackagePath was not provided and is a REQUIRED parameter'
  }

  # Get the signing certificate for the binary
  $BinCert = Get-AuthenticodeSignature $($PackagePath)

  # Check if the certificate is already installed on the machine
  $MachCert = Get-ChildItem Cert:\LocalMachine\TrustedPublisher\$($BinCert.SignerCertificate.Thumbprint) -ErrorAction Stop | Out-Null

} catch [System.Management.Automation.ItemNotFoundException] {
  # We need to install the cert
  # Get CertStore and open it as read write
  $CertStore = Get-Item Cert:\LocalMachine\TrustedPublisher
  $CertStore.Open([System.Security.Cryptography.X509Certificates.OpenFlags]::ReadWrite)
  # Add the required certificate
  $CertStore.Add($BinCert.SignerCertificate)
  # finish the job
  $CertStore.Close()

} catch {
  $invoke_obj.Success = $false
  $invoke_obj.ErrorInfo.Message = $_.Exception.Message
  $invoke_obj.ErrorInfo.Line = $_.Exception.CommandInvocation.Line
  $invoke_obj.ErrorInfo.PositionMessage = $_.Exception.CommandInvocation.PositionMessage
  $json = $invoke_obj | ConvertTo-Json -Compress -Depth 100
} finally {
  $json
}
