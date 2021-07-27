function ConvertFrom-MultiEditionDiskImage {
  <#
    .SYNOPSIS
    Formats a multi edition ISO into a single specified edition

    .DESCRIPTION
    Use a vanilla Windows Multi edition ISO as the source material to generate a
    new single edition ISO content folder or ISO file. The edition which has a
    name that matches the regex specified is selected to be the new single
    edition ISO.

    The command may have issues if you are on a system that has a highly dynamic
    storage volume state since it is going to target the last volume on the
    system as the ISO mount location.

    The command can return a folder instead of an ISO file so that you can use
    other commands on the folder before generating an ISO from it.

    .PARAMETER DiskImage
    The full path to the location of the ISO file to use as source material

    .PARAMETER Destination
    The full path to the location of the new Disk Image (ISO) generated

    .PARAMETER ImageNameRegex
    The regex pattern used to determine which edition of Windows from the multi
    edition ISO to use for the single edition ISO you are creating.

    .PARAMETER ReturnType
    The type of output you want from the command. Supports Folder and File.

    .PARAMETER ImageType
    The type of image in the diskimage that you are converting. Supports
    Install and Boot. Default value is Install.

    .PARAMETER KeepMounted
    Tell the command to leave the Disk Image mounted instead of dismounting it
    after use.

    .PARAMETER Setbootable
    Marks a volume image as being a bootable image. This argument is available
    only for Windows PE images. Only one volume image can be marked as bootable
    in a .wim file.

    .EXAMPLE
    Create a new single edition Enterprise ISO from a multi edition ISO

    PS> $ISO = "C:\Users\actodd\Desktop\en_windows_10_business_edition_version_1809_updated_april_2019_x64_dvd_62b47844.iso"
    PS> ConvertFrom-MultiEditionDiskImage -DiskImage $ISO

    Folder File                                                                                                            Mount
    ------ ----                                                                                                            -----
    False C:\Users\actodd\Desktop\en_windows_10_business_edition_version_1809_updated_april_2019_x64_dvd_62b47844_new.iso False

    .EXAMPLE
    Create a new single edition Enterprise ISO from the multi edition ISO.
    Specify a desitination path for the new Disk Image.

    PS> $ISO = "C:\Users\actodd\Desktop\en_windows_10_business_edition_version_1809_updated_april_2019_x64_dvd_62b47844.iso"
    PS> $NewImageDestination = "C:\Users\actodd\Desktop\win10_test.iso"
    PS> ConvertFrom-MultiEditionDiskImage -DiskImage $ISO -Destination $NewImageDestination

    Folder File                                   Mount
    ------ ----                                   -----
    False  C:\Users\actodd\Desktop\win10_test.iso False

    .EXAMPLE
    Create a new single edition Enterprise ISO from the multi edition ISO.
    Specify a desitination path for the new Disk Image. Keep the Disk Image mounted after use

    PS> $ISO = "C:\Users\actodd\Desktop\en_windows_10_business_edition_version_1809_updated_april_2019_x64_dvd_62b47844.iso"
    PS> $NewImageDestination = "C:\Users\actodd\Desktop\win10_test.iso"
    PS> ConvertFrom-MultiEditionDiskImage -DiskImage $ISO -Destination $NewImageDestination -KeepMounted

    Folder File                                   Mount
    ------ ----                                   -----
     False C:\Users\actodd\Desktop\win10_test.iso MSFT_DiskImage (ImagePath = "C:\Users\actodd\Desktop\en_windows_10_b..., StorageType = 1)

    .EXAMPLE
    Create a new single edition Enterprise image folder from the multi edition
    ISO. Specify a desitination path for the new Disk Image. Keep the Disk
    Image mounted after use.

    PS> $ISO = "C:\Users\actodd\Desktop\en_windows_10_business_edition_version_1809_updated_april_2019_x64_dvd_62b47844.iso"
    PS> $NewImageDestination = "C:\Users\actodd\Desktop\win10_test.iso"
    PS> ConvertFrom-MultiEditionDiskImage -DiskImage $ISO -ReturnType Folder

    Folder                                                                                                              File Mount
    ------                                                                                                              ---- -----
    C:\Users\actodd\AppData\Local\Temp\en_windows_10_business_edition_version_1809_updated_april_2019_x64_dvd_62b47844 False False

    .INPUTS
    [String[]]

    .OUTPUTS
    [DiskImageInfo]

    .LINK
    https://docs.microsoft.com/en-us/windows-hardware/manufacture/desktop/dism---deployment-image-servicing-and-management-technical-reference-for-windows
    https://docs.microsoft.com/en-us/powershell/module/dism/?view=win10-ps
    https://docs.microsoft.com/en-us/powershell/module/storage/?view=win10-ps
    https://docs.microsoft.com/en-us/windows-hardware/manufacture/desktop/oscdimg-command-line-options
  #>

  [Cmdletbinding()]
  param (
    [Alias('File')]
    [Parameter(Mandatory)]
    [ValidateScript({(Test-Path $_) -and (($_ | Split-Path -Leaf).length -lt 125)})]
    [System.IO.FileInfo]$DiskImage,

    [ValidateScript({($_ | Split-Path -Leaf).length -lt 125})]
    [System.IO.FileInfo]$Destination,

    [ValidateScript({[regex]$_})]
    [string]$ImageNameRegex = 'enterprise$',

    # TODO(actodd): Replace with enum
    [ValidateSet('File', 'Folder')]
    [String]$ReturnType = 'File',

    [ValidateSet('install', 'boot')]
    [String]$ImageType = 'install',

    [Switch]$KeepMounted,

    [Switch]$Setbootable
  )

  [DiskImageInfo]$disk_image_info = Open-DiskImage -DiskImage $DiskImage -KeepMounted:$KeepMounted

  if (-not ($disk_image_info)) {
    throw "Failed to get [DiskImageInfo] object back from Open-DiskImage"
  }
  Write-Information "ISO content root set to $($disk_image_info.ContentLocation)"

  if (-not(Test-Path $disk_image_info.ContentLocation)) {
    throw "ISO content folder not found at $($disk_image_info.ContentLocation)"
  }

  $windows_image_info = [WindowsImageInfo]::new()
  $disk_image_info.WindowsImage = $windows_image_info
  $windows_image_info.ImageType = $ImageType
  $wim_location = "sources\$($windows_image_info.ImageType).wim"

  $windows_image_info.File = Join-Path $disk_image_info.ContentLocation $wim_location
  Write-Information "ISO image location set to $($windows_image_info.File)"

  if (-not(Test-Path $windows_image_info.File)) {
    throw "Could not find install.wim at $($windows_image_info.File)"
  }

  $basic_image_info = Get-WindowsImage -ImagePath $windows_image_info.File
  $matching_image_index = $basic_image_info | Where-Object {$_.ImageName -imatch $ImageNameRegex}

  switch ($matching_image_index.count) {
    '0' {
      Write-Information "The following Image names are present:`n$($basic_image_info.ImageName -join "`n")"
      throw "Found no matching Image names with regex: '$ImageNameRegex'"
    }

    '1' {
      Write-Information "The following Image name '$($matching_image_index.ImageName)' matched the regex: '$ImageNameRegex'"
      $desired_image_obj = $matching_image_index
    }

    default {
      Write-Information "The following Image names matched:`n$($matching_image_index.ImageName -join "`n")"
      throw "Found multiple Image names that match the regex: '$ImageNameRegex'"
    }
  }

  $source_image_path = "$($windows_image_info.File.DirectoryName)\$($windows_image_info.File.BaseName)`_source.wim"
  Write-Information "Renaming image $($windows_image_info.File) to $source_image_path"
  Rename-Item -Path $windows_image_info.File -NewName $source_image_path -ErrorAction Stop

  $export_windows_image_params = @{
    'SourceImagePath'      = $source_image_path
    'SourceIndex'          = $desired_image_obj.ImageIndex
    'DestinationImagePath' = $windows_image_info.File
    'DestinationName'      = $desired_image_obj.ImageName
  }

  # Setting only applies to boot.wim (WinPe)
  if ($ImageType -eq 'boot') {
    Write-Information "Configuring Setbootable param: $Setbootable"
    $export_windows_image_params.Add('Setbootable', $Setbootable)
  }

  Write-Information "Creating new $($matching_image_index.ImageName) image at $($windows_image_info.File)"
  Export-WindowsImage @export_windows_image_params -ErrorAction Stop | Out-Null

  Write-Information "Removing source multi edition Wim file at $source_image_path"
  Remove-Item -Path $source_image_path -Recurse -Force -Confirm:$false -ErrorAction Stop

  if ($ReturnType -eq 'File') {
    if ('Destination' -in $PSBoundParameters.Keys) {
      $disk_image_info.File = $Destination
    }

    $save_diskimage_params = @{
      'DiskImageInfoObj' = $disk_image_info
      'Force' = $true
    }
    $disk_image_info = Save-DiskImage @save_diskimage_params
  }
  elseif ($ReturnType -eq 'Folder') {
    $disk_image_info.File = $null
  }
  else {
    throw "Unknown ReturnType: $ReturnType"
  }

  $disk_image_info | Write-Output
}