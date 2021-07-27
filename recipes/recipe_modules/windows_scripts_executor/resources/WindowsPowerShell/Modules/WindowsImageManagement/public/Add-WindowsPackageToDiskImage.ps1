function Add-WindowsPackageToDiskImage {
  <#
    .SYNOPSIS
    Add a Windows Package to a Disk Image file or folder

    .DESCRIPTION
    Add a Windows Package to a Disk Image file (ISO) or a folder of its contents.
    At its essense this is a wrapper for Add-WindowsPackage and there for has all
    the same support and limitations.

    .PARAMETER DiskImage
    The disk image file or folder to add the Windows package to

    .PARAMETER ImageIndex
    The index id of the image to add the package too. The default value is '1'.

    .PARAMETER PackagePath
    The full path to the package being added

    .PARAMETER ImageType
    The type of image to work on, ether install or boot. The default value is
    'Install'.

    .EXAMPLE
    Add the package 'c:\packages\package.cab' to the disk image 'C:\win10.iso'
    using the default values for the ImageType and Index.

    PS> Add-WindowsPackageToDiskImage -DiskImage C:\win10.iso -PackagePath "c:\packages\package.cab"

    .EXAMPLE
    Add the package 'c:\packages\powershell_support.cab' to the disk image
    'C:\win10.iso', and specify the image type to be 'Boot' with an index of 2.

    PS> Add-WindowsPackageToDiskImage -DiskImage C:\win10.iso -PackagePath "c:\packages\package.cab" -ImageType Boot -ImageIndex 2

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
    [ValidateScript({(Test-Path -Path $_ -PathType Leaf) -notcontains $false})]
    [System.IO.FileInfo[]]$PackagePath,

    [ValidateSet('boot','install')]
    [String]$ImageType = 'install',

    [Switch]$Force
  )

  $open_disk_image_environment_params = @{
    'DiskImage' = $DiskImage
    'ImageType' = $ImageType
    'ImageIndex' = $ImageIndex
  }
  [DiskImageInfo]$disk_image_info = Open_DiskImageEnvironment @open_disk_image_environment_params

  Write-Information "Beginning to process $($PackagePath.Count) packages"
  foreach ($package in $PackagePath) {
    Write-Information "Attempting to add package to image: $($package.FullName)"
    $add_windowspackage_params = @{
      'PackagePath' = $package
      'Path' = $disk_image_info.WindowsImage.ContentLocation
    }
    $null = Add-WindowsPackage @add_windowspackage_params
  }

  $disk_image_info = Close_DiskImageEnvironment -DiskImageInfoObj $disk_image_info -Force:$Force

  $disk_image_info | Write-Output
}