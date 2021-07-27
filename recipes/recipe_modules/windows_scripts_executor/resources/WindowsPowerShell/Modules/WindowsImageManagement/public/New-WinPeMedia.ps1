function New-WinPeMedia {
  <#
    .SYNOPSIS
      Limited port of the Windows Deployment and Assessment Kit's
      MakeWinPEMedia.cmd tool.
  #>

  [cmdletbinding()]
  param (
    [Parameter(Mandatory)]
    [ValidateSet('iso', 'ufd')]
    [String]$MediaType,

    [Parameter(Mandatory)]
    [String]$SourceDirectory,

    [Parameter(Mandatory)]
    [String]$Destination,

    [String]$BootData,

    [String]$OscdimgName = 'Oscdimg.exe'
  )

  $TEMPL = 'media'
  $FWFILES = 'fwfiles'

  if ('BootData' -notin $PSBoundParameters.Keys) {
    if (Test-Path "$SourceDirectory\$FWFILES\etfsboot.com") {
      Write-Information "Setting BootData to dual UEFI & BIOS"
      $BootData = "2#p0,e,b$SourceDirectory\$FWFILES\etfsboot.com#pEF,e,b$SourceDirectory\$FWFILES\efisys.bin"
    }
    elseif (Test-Path "$SourceDirectory\$FWFILES\efisys.bin") {
      Write-Information "Setting BootData to BIOS"
      $BootData = "1#pEF,e,b$SourceDirectory\$FWFILES\efisys.bin"
    }
    else {
      throw "Boot Files not found in $SourceDirectory\$FWFILES"
    }
  }
  Write-Verbose "BootData set to $BootData"

  & $OscdimgName -bootdata:$BootData -u1 -udfver102 "$SourceDirectory\$TEMPL" $Destination
}