Function New-WinPE {
  <#
    .SYNOPSIS
      Create a WindowsPE ISO that can be used as part of a image installation
      process.

    .DESCRIPTION
      Utilize many of the functions provided by the WindowsImageManager Module
      to build and customize a Windows Preinstallation Environment. This
      includes adding Cab files and other file type artifacts to the OS.
      When finished it will output an ISO file to the destination specified.

    .PARAMETER WinpeDestination
      The location to put the finished WinPE ISO

    .PARAMETER WinpeArch
      The architecture version of WinPE to build. Supported values are amd64,
      x86, arm, arm64

    .PARAMETER WinpeDirectory
      The directory to use for creating WinPE. If not specified a Temp
      dir will be used.

    .PARAMETER WinpeCabFilesToAdd
      The name of a cab file that came with the Windows Assesment and
      Deployment Kit (Windows ADK). This function will search for the cab
      file matching the architecture specified. It does this by looking up
      the root path of the Windows ADK in the registry and then adding the
      know cab location path based on architecture. It then performs a
      recursive search for the cab name provided. These cab files will then be
      loaded into the offline Winpe so that their functionality is included in
      the Winpe.

    .PARAMETER WinpeDriversToAdd
      The list of drivers by path that need to be added into the winpe. This
      can be a full path or a folder name.
      E.g. C:\Program Files\Common Files\VMware\Drivers\vmxnet3

    .PARAMETER FilesToAddConfig
      Json File containing the list of files to add to the winpe image. The
      destination is relative to the root of the winpe file system. You can
      think of it as X:\.

      [
        {
          "Destination":  "Windows\\System32\\startnet.cmd",
          "Source":  "C:\\Users\\actodd\\Desktop\\GCE_Win10_1809\\Startnet.cmd"
        },
        {
          "Destination":  "Windows\\System32\\Invoke-PSScript.ps1",
          "Source":  "C:\\Users\\actodd\\Desktop\\GCE_Win10_1809\\Invoke-PSScript.ps1"
        }
      ]
  #>

  [cmdletbinding()]
  param (
    [Parameter(Mandatory)]
    [String]$WinpeDestination,

    [Parameter(Mandatory)]
    [ValidateSet('amd64','x86','arm','arm64')]
    [String]$WinpeArch,

    [String]$WinpeDirectory = (Join-Path $env:Temp (New-Guid).GUID),

    [String[]]$WinpeCabFilesToAdd,

    [ValidateScript({Test-Path $_})]
    [String[]]$WinpeDriversToAdd,

    [ValidateScript({Test-Path $_})]
    [String]$FilesToAddConfig,

    [Switch]$SkipCleanup
  )

  [system.collections.arraylist]$cleanup_commands = @()

  try {
    Copy-PE -WinpeArch $WinpeArch -Destination $WinpeDirectory -InformationAction $InformationPreference
    Write-Information "Registering WinPE directory cleanup command"
    $cleanup_commands.insert(0, @{
        'Scriptblock' = {Remove-Item -Path $args[0] -Recurse}
        'ArgumentList' = $WinpeDirectory
      }
    )

    Write-Information 'Checking for files and folders to add'
    if ('FilesToAddConfig' -in $PSBoundParameters.Keys) {
      $config_contents = Get-Content -Path $FilesToAddConfig | ConvertFrom-Json -ErrorAction Stop
      $info_objs = @()
      foreach ($i in $config_contents) {
        $info_objs += [WindowsImageDependenciesInfo]::new($i)
      }

      $add_filetodiskimage_param = @{
        'DiskImage' = "$WinpeDirectory\media"
        'DependencyInfoObj' = $info_objs
        'ImageType' = 'boot'
        'Force' = $true
        'InformationAction' = $InformationPreference
        'Verbose' = $VerbosePreference
      }
      Add-FileToDiskImage @add_filetodiskimage_param
    }

    Write-Information "Checking for Cab files to add"
    if ('WinpeCabFilesToAdd' -in $PSBoundParameters.keys) {
      $winpe_arch_root = Join-Path $env:WinPERoot $WinpeArch
      $cab_paths = @()
      foreach ($cab in $WinpeCabFilesToAdd) {
        $cab_path = Get-ChildItem -Path $winpe_arch_root -Recurse -Filter $cab
        if ($cab_path) {
          $cab_paths += $cab_path.FullName
        } else {
          throw "Error: Failed to find $cab"
        }
      }

      $add_WindowsPackageToDiskImage = @{
        'DiskImage' = "$WinpeDirectory\media"
        'PackagePath' = $cab_paths
        'ImageType' = 'boot'
        'Force' = $true
        'InformationAction' = $InformationPreference
        'Verbose' = $VerbosePreference
      }
      Add-WindowsPackageToDiskImage @add_WindowsPackageToDiskImage
    }

    Write-Information "Checking for drivers to add"
    if ('WinpeDriversToAdd' -in $PSBoundParameters.keys) {
      $add_WindowsDriverToDiskImage = @{
        'DiskImage' = "$WinpeDirectory\media"
        'DriverPath' = $WinpeDriversToAdd
        'ImageType' = 'boot'
        'Force' = $true
        'InformationAction' = $InformationPreference
        'Verbose' = $VerbosePreference
      }
      Add-WindowsDriverToDiskImage @add_WindowsDriverToDiskImage
    }

    $new_winpemedia_param = @{
      'MediaType' = 'iso'
      'SourceDirectory' = $WinpeDirectory
      'Destination' = $WinpeDestination
    }
    New-WinPeMedia @new_winpemedia_param
  }
  finally {
    if (-not $SkipCleanup) {
      try {
        foreach ($c in $cleanup_commands) {
          Write-Information "Invoking cleanup command:`n$($c.Scriptblock.ToString())"
          Invoke-Command @c
        }
      } catch {
        Write-Error $_
      }
    } else {
      Write-Information 'Skipping Cleanup'
    }
  }
}