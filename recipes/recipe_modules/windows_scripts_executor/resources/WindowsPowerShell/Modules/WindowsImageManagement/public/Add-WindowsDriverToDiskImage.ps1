function Add-WindowsDriverToDiskImage {
  <#
    .SYNOPSIS
    Add a Windows Driver to a Disk Image file or folder

    .DESCRIPTION
    Add a Windows Driver to a Disk Image file (ISO) or a folder of its contents.
    At its essense this is a wrapper for Add-WindowsDriver and there for has all
    the same support and limitations.

    .PARAMETER DiskImage
    The disk image file or folder to add the Windows Driver(s) to.

    .PARAMETER ImageIndex
    The index id of the image to add the Driver too. The default value is '1'.

    .PARAMETER DriverPath
    The full path to the Driver file or folder being added to the Disk Image.
    If a folder is specified, all drivers in the folder will be added.

    .PARAMETER ImageType
    The type of image to work on, ether install or boot. The default value is
    'Install'.

    .EXAMPLE
    Add the Driver 'c:\Drivers\Driver.inf' to the disk image 'C:\win10.iso'
    using the default values for the ImageType and Index.

    PS> Add-WindowsDriverToDiskImage -DiskImage C:\win10.iso -DriverPath "c:\Drivers\Driver.cab"

    .EXAMPLE
    Add the Drivers in 'c:\Drivers' to the disk image 'C:\win10.iso', and specify
    the image type to be 'Boot' with an index of 2.

    PS> Add-WindowsDriverToDiskImage -DiskImage C:\win10.iso -DriverPath "c:\Drivers" -ImageType Boot -ImageIndex 2

    .INPUT
    [String[]]
    [int]

    .OUTPUT
    [DiskImageInfo]
  #>
  [cmdletbinding()]
  param (
    [parameter(Mandatory)]
    [ValidateScript({Test-Path $_})]
    [System.IO.FileInfo]$DiskImage,

    [int]$ImageIndex = 1,

    [Parameter(Mandatory)]
    [ValidateScript({Test-Path -Path $_})]
    [String[]]$DriverPath,

    [ValidateSet('boot','install')]
    [String]$ImageType = 'install',

    [Switch]$Force
  )

  $open_disk_image_environment_params = @{
    'DiskImage' = $DiskImage
    'ImageType' = $ImageType
    'ImageIndex' = $ImageIndex
    'InformationAction' = $InformationPreference
    'Verbose' = $VerbosePreference
  }
  [DiskImageInfo]$disk_image_info = Open_DiskImageEnvironment @open_disk_image_environment_params

  Write-Information "Beginning to process drivers"
  foreach ($path in $DriverPath) {
    Write-Verbose "Processing driver $path"
    if (Test-Path $path) {
      Write-Verbose "Found $path"
    } else {
      throw "Failed to add driver $path to $($disk_image_info.WindowsImage.ContentLocation)"
    }

    $add_windows_driver_params = @{
      'Path' = $disk_image_info.WindowsImage.ContentLocation
      'Driver' = $path
      'InformationAction' = $InformationPreference
      'Verbose' = $VerbosePreference
    }

    if (Test-Path $path -PathType Container) {
      $add_windows_driver_params.Add('Recurse', $true)
    }

    Add-WindowsDriver @add_windows_driver_params | Out-Null
  }

  $close_DiskImageEnvironment = @{
    'DiskImageInfoObj' = $disk_image_info
    'Force' = $Force
    'InformationAction' = $InformationPreference
    'Verbose' = $VerbosePreference
  }
  $disk_image_info = Close_DiskImageEnvironment @close_DiskImageEnvironment

  $disk_image_info | Write-Output
}